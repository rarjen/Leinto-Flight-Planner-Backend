package usecase

import (
	"context"
	"golang-clean-architecture/internal/entity"
	"golang-clean-architecture/internal/model"
	"golang-clean-architecture/internal/model/converter"
	"golang-clean-architecture/internal/repository"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type AircraftUseCase struct {
	DB                 *gorm.DB
	Log                *logrus.Logger
	Validate           *validator.Validate
	AircraftRepository *repository.AircraftRepository
}

func NewAircraftUseCase(db *gorm.DB, logger *logrus.Logger, validate *validator.Validate,
	aircraftRepository *repository.AircraftRepository) *AircraftUseCase {
	return &AircraftUseCase{
		DB:                 db,
		Log:                logger,
		Validate:           validate,
		AircraftRepository: aircraftRepository,
	}
}

func (c *AircraftUseCase) Search(ctx context.Context, request *model.SearchAircraftRequest) ([]model.AircraftResponse, int64, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(request); err != nil {
		c.Log.WithError(err).Warn("error validating search aircraft request")
		return nil, 0, fiber.ErrBadRequest
	}

	aircrafts, total, err := c.AircraftRepository.Search(tx, request)
	if err != nil {
		c.Log.WithError(err).Error("error searching aircrafts")
		return nil, 0, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error committing search aircraft transaction")
		return nil, 0, fiber.ErrInternalServerError
	}

	responses := make([]model.AircraftResponse, len(aircrafts))
	for i := range aircrafts {
		responses[i] = *converter.AircraftToResponse(&aircrafts[i])
	}

	return responses, total, nil
}

func (c *AircraftUseCase) Get(ctx context.Context, request *model.GetAircraftRequest) (*model.AircraftResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(request); err != nil {
		c.Log.WithError(err).Warn("error validating get aircraft request")
		return nil, fiber.ErrBadRequest
	}

	aircraft := new(entity.Aircraft)
	identifier := strings.TrimSpace(request.ID)
	var err error
	if _, parseErr := uuid.Parse(identifier); parseErr == nil {
		err = c.AircraftRepository.FindById(tx, aircraft, identifier)
	} else {
		err = c.AircraftRepository.FindByIcaoName(tx, aircraft, identifier)
	}
	if err != nil {
		c.Log.WithError(err).Warn("aircraft not found")
		return nil, fiber.ErrNotFound
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error committing get aircraft transaction")
		return nil, fiber.ErrInternalServerError
	}

	return converter.AircraftToResponse(aircraft), nil
}
