package entity

import (
	"time"

	"github.com/google/uuid"
)

const (
	FlightStatusOnProgress = "ON_PROGRESS"
	FlightStatusCompleted  = "COMPLETED"
	FlightStatusExpired    = "EXPIRED"
	FlightStatusCancelled  = "CANCELLED"
)

type FlightLog struct {
	ID                 uuid.UUID  `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	Username           string     `gorm:"column:username"`
	Origin             string     `gorm:"column:origin"`
	Destination        string     `gorm:"column:destination"`
	AircraftType       string     `gorm:"column:aircraft_type"`
	FlightDate         time.Time  `gorm:"column:flight_date"`
	FlightDateZuluTime time.Time  `gorm:"column:flight_date_zulu_time"`
	FlightDuration     int64      `gorm:"column:flight_duration"`
	FlightStatus       string     `gorm:"column:flight_status"`
	ExpiredTime        int64      `gorm:"column:expired_time"`
	IsActive           bool       `gorm:"column:is_active"`
	DeletedAt          *time.Time `gorm:"column:deleted_at"`
	DeletedBy          *string    `gorm:"column:deleted_by"`
	CreatedAt          time.Time  `gorm:"column:created_at;autoCreateTime"`
	CreatedBy          string     `gorm:"column:created_by"`
	ModifiedAt         time.Time  `gorm:"column:modified_at;autoCreateTime;autoUpdateTime"`
	ModifiedBy         string     `gorm:"column:modified_by"`
}

func (f *FlightLog) TableName() string {
	return "flight_logs"
}
