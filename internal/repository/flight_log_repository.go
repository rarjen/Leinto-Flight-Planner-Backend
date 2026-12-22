package repository

import (
	"golang-clean-architecture/internal/entity"
	"golang-clean-architecture/internal/model"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type FlightLogRepository struct {
	Repository[entity.FlightLog]
	Log *logrus.Logger
}

func NewFlightLogRepository(log *logrus.Logger) *FlightLogRepository {
	return &FlightLogRepository{
		Log: log,
	}
}

func (r *FlightLogRepository) FindByIdActive(db *gorm.DB, flightLog *entity.FlightLog, id string) error {
	return db.Where("id = ? AND deleted_at IS NULL", id).Take(flightLog).Error
}

func (r *FlightLogRepository) FindByIdAndUsername(db *gorm.DB, flightLog *entity.FlightLog, id string, username string) error {
	return db.Where("id = ? AND username = ? AND deleted_at IS NULL", id, username).Take(flightLog).Error
}

func (r *FlightLogRepository) FindLastByUsername(db *gorm.DB, flightLog *entity.FlightLog, username string) error {
	return db.Where("username = ? AND deleted_at IS NULL", username).
		Order("created_at DESC, id DESC").
		Take(flightLog).Error
}

func (r *FlightLogRepository) Search(db *gorm.DB, request *model.SearchFlightLogRequest) ([]entity.FlightLog, int64, error) {
	var flightLogs []entity.FlightLog
	if err := db.Scopes(r.FilterFlightLog(request)).
		Order("created_at DESC, id DESC").
		Offset((request.Page - 1) * request.Size).
		Limit(request.Size).
		Find(&flightLogs).Error; err != nil {
		return nil, 0, err
	}

	var total int64 = 0
	if err := db.Model(&entity.FlightLog{}).Scopes(r.FilterFlightLog(request)).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	return flightLogs, total, nil
}

type flightLogStatsResult struct {
	TotalFlight   int64 `gorm:"column:total_flight"`
	TotalDuration int64 `gorm:"column:total_duration"`
}

func (r *FlightLogRepository) GetStatisticsByUsername(db *gorm.DB, username string) (int64, int64, error) {
	var result flightLogStatsResult
	err := db.Model(&entity.FlightLog{}).
		Select("COUNT(*) AS total_flight, COALESCE(SUM(flight_duration), 0) AS total_duration").
		Where("username = ? AND flight_status = ? AND deleted_at IS NULL", username, entity.FlightStatusCompleted).
		Scan(&result).Error
	if err != nil {
		return 0, 0, err
	}
	return result.TotalFlight, result.TotalDuration, nil
}

func (r *FlightLogRepository) FilterFlightLog(request *model.SearchFlightLogRequest) func(tx *gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		tx = tx.Where("deleted_at IS NULL")

		if username := request.Username; username != "" {
			tx = tx.Where("username = ?", username)
		}

		if origin := request.Origin; origin != "" {
			tx = tx.Where("origin ILIKE ?", "%"+origin+"%")
		}

		if destination := request.Destination; destination != "" {
			tx = tx.Where("destination ILIKE ?", "%"+destination+"%")
		}

		if aircraftType := request.AircraftType; aircraftType != "" {
			tx = tx.Where("aircraft_type ILIKE ?", "%"+aircraftType+"%")
		}

		if status := request.FlightStatus; status != "" {
			tx = tx.Where("flight_status = ?", status)
		}

		return tx
	}
}

func (r *FlightLogRepository) SoftDelete(db *gorm.DB, id string, username string, deletedBy string) error {
	now := time.Now().UTC()
	query := db.Model(&entity.FlightLog{}).Where("id = ? AND deleted_at IS NULL", id)
	if username != "" {
		query = query.Where("username = ?", username)
	}
	return query.Updates(map[string]any{
		"deleted_at":  now,
		"deleted_by":  deletedBy,
		"is_active":   false,
		"modified_at": now,
		"modified_by": deletedBy,
	}).Error
}

func (r *FlightLogRepository) CompleteExpiredFlights(db *gorm.DB, nowUnix int64) (int64, error) {
	now := time.Now().UTC()
	result := db.Model(&entity.FlightLog{}).
		Where("flight_status = ? AND expired_time <= ? AND is_active = ? AND deleted_at IS NULL",
			entity.FlightStatusOnProgress, nowUnix, true).
		Updates(map[string]any{
			"flight_status": entity.FlightStatusCompleted,
			"modified_at":   now,
			"modified_by":   "SYSTEM_CRON",
		})
	return result.RowsAffected, result.Error
}

