package usecase

import (
	"context"
	"errors"
	"fmt"
	"golang-clean-architecture/internal/entity"
	"golang-clean-architecture/internal/model"
	"golang-clean-architecture/internal/model/converter"
	"golang-clean-architecture/internal/repository"
	"math"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const flightLogExpiryDuration = 48 * time.Hour

type FlightLogUseCase struct {
	DB                  *gorm.DB
	Log                 *logrus.Logger
	Validate            *validator.Validate
	FlightLogRepository *repository.FlightLogRepository
}

func NewFlightLogUseCase(db *gorm.DB, logger *logrus.Logger, validate *validator.Validate,
	flightLogRepository *repository.FlightLogRepository) *FlightLogUseCase {
	return &FlightLogUseCase{
		DB:                  db,
		Log:                 logger,
		Validate:            validate,
		FlightLogRepository: flightLogRepository,
	}
}

func (c *FlightLogUseCase) Create(ctx context.Context, request *model.CreateFlightLogRequest) (*model.FlightLogResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(request); err != nil {
		c.Log.WithError(err).Warn("error validating create flight log request")
		return nil, fiber.ErrBadRequest
	}

	lastFlight := new(entity.FlightLog)
	err := c.FlightLogRepository.FindLastByUsername(tx, lastFlight, request.Username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.Log.WithError(err).Error("error checking last flight log")
		return nil, fiber.ErrInternalServerError
	}
	if err == nil && lastFlight.FlightStatus == entity.FlightStatusOnProgress {
		return nil, fiber.NewError(
			fiber.StatusConflict,
			fmt.Sprintf(
				"cannot create new flight log: active flight %s -> %s (%s, id: %s) is still ON_PROGRESS; please complete or cancel it first",
				lastFlight.Origin,
				lastFlight.Destination,
				lastFlight.AircraftType,
				lastFlight.ID.String(),
			),
		)
	}

	now := time.Now().UTC()
	zuluTime := request.FlightDate.UTC()
	expiredTime := zuluTime.Add(flightLogExpiryDuration).Unix()

	flightLog := &entity.FlightLog{
		ID:                 uuid.New(),
		Username:           request.Username,
		Origin:             strings.ToUpper(request.Origin),
		Destination:        strings.ToUpper(request.Destination),
		AircraftType:       request.AircraftType,
		FlightDate:         request.FlightDate,
		FlightDateZuluTime: zuluTime,
		FlightDuration:     request.FlightDuration,
		FlightStatus:       entity.FlightStatusOnProgress,
		ExpiredTime:        expiredTime,
		IsActive:           true,
		CreatedAt:          now,
		CreatedBy:          request.Username,
		ModifiedAt:         now,
		ModifiedBy:         request.Username,
	}

	if err := c.FlightLogRepository.Create(tx, flightLog); err != nil {
		c.Log.WithError(err).Error("error creating flight log")
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error committing create flight log transaction")
		return nil, fiber.ErrInternalServerError
	}

	return converter.FlightLogToResponse(flightLog), nil
}

func (c *FlightLogUseCase) findFlightLog(tx *gorm.DB, flightLog *entity.FlightLog, id string, username string) error {
	if username != "" {
		return c.FlightLogRepository.FindByIdAndUsername(tx, flightLog, id, username)
	}
	return c.FlightLogRepository.FindByIdActive(tx, flightLog, id)
}

func (c *FlightLogUseCase) Get(ctx context.Context, request *model.GetFlightLogRequest) (*model.FlightLogResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(request); err != nil {
		c.Log.WithError(err).Warn("error validating get flight log request")
		return nil, fiber.ErrBadRequest
	}

	flightLog := new(entity.FlightLog)
	if err := c.findFlightLog(tx, flightLog, request.ID, request.Username); err != nil {
		c.Log.WithError(err).Warn("flight log not found")
		return nil, fiber.ErrNotFound
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error committing get flight log transaction")
		return nil, fiber.ErrInternalServerError
	}

	return converter.FlightLogToResponse(flightLog), nil
}

func (c *FlightLogUseCase) Search(ctx context.Context, request *model.SearchFlightLogRequest) ([]model.FlightLogResponse, *model.FlightLogStatistics, int64, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(request); err != nil {
		c.Log.WithError(err).Warn("error validating search flight log request")
		return nil, nil, 0, fiber.ErrBadRequest
	}

	flightLogs, total, err := c.FlightLogRepository.Search(tx, request)
	if err != nil {
		c.Log.WithError(err).Error("error searching flight logs")
		return nil, nil, 0, fiber.ErrInternalServerError
	}

	totalFlight, totalDuration, err := c.FlightLogRepository.GetStatisticsByUsername(tx, request.Username)
	if err != nil {
		c.Log.WithError(err).Error("error getting flight log statistics")
		return nil, nil, 0, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error committing search flight log transaction")
		return nil, nil, 0, fiber.ErrInternalServerError
	}

	responses := make([]model.FlightLogResponse, len(flightLogs))
	for i := range flightLogs {
		responses[i] = *converter.FlightLogToResponse(&flightLogs[i])
	}

	totalHour := math.Round((float64(totalDuration)/3600.0)*100) / 100
	stats := &model.FlightLogStatistics{
		TotalFlight: totalFlight,
		TotalHour:   totalHour,
	}

	return responses, stats, total, nil
}

func (c *FlightLogUseCase) Update(ctx context.Context, request *model.UpdateFlightLogRequest) (*model.FlightLogResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(request); err != nil {
		c.Log.WithError(err).Warn("error validating update flight log request")
		return nil, fiber.ErrBadRequest
	}

	flightLog := new(entity.FlightLog)
	if err := c.findFlightLog(tx, flightLog, request.ID, request.Username); err != nil {
		c.Log.WithError(err).Warn("flight log not found")
		return nil, fiber.ErrNotFound
	}

	lastFlight := new(entity.FlightLog)
	if err := c.FlightLogRepository.FindLastByUsername(tx, lastFlight, flightLog.Username); err != nil {
		c.Log.WithError(err).Error("error finding last flight log")
		return nil, fiber.ErrInternalServerError
	}

	if lastFlight.ID != flightLog.ID {
		return nil, fiber.NewError(fiber.StatusForbidden, "only the last flight log can be edited")
	}

	modifiedBy := request.Username
	if modifiedBy == "" {
		modifiedBy = flightLog.Username
	}

	now := time.Now().UTC()
	zuluTime := request.FlightDate.UTC()
	flightLog.Origin = strings.ToUpper(request.Origin)
	flightLog.Destination = strings.ToUpper(request.Destination)
	flightLog.AircraftType = request.AircraftType
	flightLog.FlightDate = request.FlightDate
	flightLog.FlightDateZuluTime = zuluTime
	flightLog.FlightDuration = request.FlightDuration
	flightLog.ExpiredTime = zuluTime.Add(flightLogExpiryDuration).Unix()
	if request.FlightStatus != "" {
		flightLog.FlightStatus = request.FlightStatus
	}
	flightLog.ModifiedAt = now
	flightLog.ModifiedBy = modifiedBy

	if err := c.FlightLogRepository.Update(tx, flightLog); err != nil {
		c.Log.WithError(err).Error("error updating flight log")
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error committing update flight log transaction")
		return nil, fiber.ErrInternalServerError
	}

	return converter.FlightLogToResponse(flightLog), nil
}

func (c *FlightLogUseCase) UpdateStatus(ctx context.Context, request *model.UpdateFlightLogStatusRequest) (*model.FlightLogResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(request); err != nil {
		c.Log.WithError(err).Warn("error validating update flight log status request")
		return nil, fiber.ErrBadRequest
	}

	flightLog := new(entity.FlightLog)
	if err := c.findFlightLog(tx, flightLog, request.ID, request.Username); err != nil {
		c.Log.WithError(err).Warn("flight log not found")
		return nil, fiber.ErrNotFound
	}

	lastFlight := new(entity.FlightLog)
	if err := c.FlightLogRepository.FindLastByUsername(tx, lastFlight, flightLog.Username); err != nil {
		c.Log.WithError(err).Error("error finding last flight log")
		return nil, fiber.ErrInternalServerError
	}

	if lastFlight.ID != flightLog.ID {
		return nil, fiber.NewError(fiber.StatusForbidden, "only the last flight log can be edited")
	}

	modifiedBy := request.Username
	if modifiedBy == "" {
		modifiedBy = flightLog.Username
	}

	flightLog.FlightStatus = request.FlightStatus
	flightLog.ModifiedAt = time.Now().UTC()
	flightLog.ModifiedBy = modifiedBy

	if err := c.FlightLogRepository.Update(tx, flightLog); err != nil {
		c.Log.WithError(err).Error("error updating flight log status")
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error committing update flight log status transaction")
		return nil, fiber.ErrInternalServerError
	}

	return converter.FlightLogToResponse(flightLog), nil
}

func (c *FlightLogUseCase) Delete(ctx context.Context, request *model.DeleteFlightLogRequest) error {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(request); err != nil {
		c.Log.WithError(err).Warn("error validating delete flight log request")
		return fiber.ErrBadRequest
	}

	flightLog := new(entity.FlightLog)
	if err := c.findFlightLog(tx, flightLog, request.ID, request.Username); err != nil {
		c.Log.WithError(err).Warn("flight log not found")
		return fiber.ErrNotFound
	}

	deletedBy := request.Username
	if deletedBy == "" {
		deletedBy = flightLog.Username
	}

	if err := c.FlightLogRepository.SoftDelete(tx, request.ID, request.Username, deletedBy); err != nil {
		c.Log.WithError(err).Error("error soft deleting flight log")
		return fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error committing delete flight log transaction")
		return fiber.ErrInternalServerError
	}

	return nil
}

func (c *FlightLogUseCase) CompleteExpiredFlights(ctx context.Context) (int64, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	updatedCount, err := c.FlightLogRepository.CompleteExpiredFlights(tx, time.Now().UTC().Unix())
	if err != nil {
		c.Log.WithError(err).Error("error completing expired flight logs")
		return 0, err
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error committing complete expired flight logs transaction")
		return 0, err
	}

	if updatedCount > 0 {
		c.Log.Infof("Auto-completed %d expired flight log(s)", updatedCount)
	}

	return updatedCount, nil
}

