package repository

import (
	"golang-clean-architecture/internal/entity"
	"golang-clean-architecture/internal/model"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type AircraftRepository struct {
	Repository[entity.Aircraft]
	Log *logrus.Logger
}

func NewAircraftRepository(log *logrus.Logger) *AircraftRepository {
	return &AircraftRepository{
		Log: log,
	}
}

func (r *AircraftRepository) FindByIcaoName(db *gorm.DB, aircraft *entity.Aircraft, icaoName string) error {
	return db.Where("UPPER(icao_name) = UPPER(?)", icaoName).Take(aircraft).Error
}

func (r *AircraftRepository) Search(db *gorm.DB, request *model.SearchAircraftRequest) ([]entity.Aircraft, int64, error) {
	var aircrafts []entity.Aircraft
	if err := db.Scopes(r.FilterAircraft(request)).
		Order("manufacture ASC, icao_name ASC").
		Offset((request.Page - 1) * request.Size).
		Limit(request.Size).
		Find(&aircrafts).Error; err != nil {
		return nil, 0, err
	}

	var total int64 = 0
	if err := db.Model(&entity.Aircraft{}).Scopes(r.FilterAircraft(request)).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	return aircrafts, total, nil
}

func (r *AircraftRepository) FilterAircraft(request *model.SearchAircraftRequest) func(tx *gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if search := request.Search; search != "" {
			pattern := "%" + search + "%"
			tx = tx.Where("icao_name ILIKE ? OR manufacture ILIKE ? OR type ILIKE ?", pattern, pattern, pattern)
		}

		if icaoName := request.IcaoName; icaoName != "" {
			tx = tx.Where("icao_name ILIKE ?", "%"+icaoName+"%")
		}

		if manufacture := request.Manufacture; manufacture != "" {
			tx = tx.Where("manufacture ILIKE ?", "%"+manufacture+"%")
		}

		if aircraftType := request.Type; aircraftType != "" {
			tx = tx.Where("type ILIKE ?", "%"+aircraftType+"%")
		}

		return tx
	}
}
