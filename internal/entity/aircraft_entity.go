package entity

import (
	"time"

	"github.com/google/uuid"
)

type Aircraft struct {
	ID          uuid.UUID `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	IcaoName    string    `gorm:"column:icao_name;uniqueIndex"`
	Manufacture string    `gorm:"column:manufacture"`
	Type        string    `gorm:"column:type"`
	CruiseAlt   int       `gorm:"column:cruise_alt"`
	CruiseSpeed int       `gorm:"column:cruise_speed"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	ModifiedAt  time.Time `gorm:"column:modified_at;autoCreateTime;autoUpdateTime"`
}

func (a *Aircraft) TableName() string {
	return "aircrafts"
}
