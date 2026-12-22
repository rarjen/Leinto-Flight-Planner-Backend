package model

import "time"

type FlightLogResponse struct {
	ID                 string    `json:"id"`
	Username           string    `json:"username"`
	Origin             string    `json:"origin"`
	Destination        string    `json:"destination"`
	AircraftType       string    `json:"aircraft_type"`
	FlightDate         time.Time `json:"flight_date"`
	FlightDateZuluTime time.Time `json:"flight_date_zulu_time"`
	FlightDuration     int64     `json:"flight_duration"`
	FlightStatus       string    `json:"flight_status"`
	ExpiredTime        int64     `json:"expired_time"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	CreatedBy          string    `json:"created_by"`
	ModifiedAt         time.Time `json:"modified_at"`
	ModifiedBy         string    `json:"modified_by"`
}

type FlightLogStatistics struct {
	TotalFlight int64   `json:"total_flight"`
	TotalHour   float64 `json:"total_hour"`
}

type FlightLogListResponse struct {
	Data       []FlightLogResponse  `json:"data"`
	Statistics *FlightLogStatistics `json:"statistics"`
	Paging     *PageMetadata        `json:"paging,omitempty"`
}

type CreateFlightLogRequest struct {
	Username       string    `json:"username" validate:"required,max=255"`
	Origin         string    `json:"origin" validate:"required,min=3,max=4"`
	Destination    string    `json:"destination" validate:"required,min=3,max=4"`
	AircraftType   string    `json:"aircraft_type" validate:"required,max=255"`
	FlightDate     time.Time `json:"flight_date" validate:"required"`
	FlightDuration int64     `json:"flight_duration" validate:"required,gt=0"`
}

type UpdateFlightLogRequest struct {
	Username       string    `json:"username" validate:"omitempty,max=255"`
	ID             string    `json:"-" validate:"required,uuid"`
	Origin         string    `json:"origin" validate:"required,min=3,max=4"`
	Destination    string    `json:"destination" validate:"required,min=3,max=4"`
	AircraftType   string    `json:"aircraft_type" validate:"required,max=255"`
	FlightDate     time.Time `json:"flight_date" validate:"required"`
	FlightDuration int64     `json:"flight_duration" validate:"required,gt=0"`
	FlightStatus   string    `json:"flight_status" validate:"omitempty,oneof=ON_PROGRESS COMPLETED EXPIRED CANCELLED"`
}

type UpdateFlightLogStatusRequest struct {
	Username     string `json:"username" validate:"omitempty,max=255"`
	ID           string `json:"-" validate:"required,uuid"`
	FlightStatus string `json:"flight_status" validate:"required,oneof=ON_PROGRESS COMPLETED EXPIRED CANCELLED"`
}

type GetFlightLogRequest struct {
	Username string `json:"-" validate:"omitempty,max=255"`
	ID       string `json:"-" validate:"required,uuid"`
}

type DeleteFlightLogRequest struct {
	Username string `json:"-" validate:"omitempty,max=255"`
	ID       string `json:"-" validate:"required,uuid"`
}

type SearchFlightLogRequest struct {
	Username     string `json:"username" validate:"required,max=255"`
	Origin       string `json:"origin" validate:"max=4"`
	Destination  string `json:"destination" validate:"max=4"`
	AircraftType string `json:"aircraft_type" validate:"max=255"`
	FlightStatus string `json:"flight_status" validate:"omitempty,oneof=ON_PROGRESS COMPLETED EXPIRED CANCELLED"`
	Page         int    `json:"page" validate:"min=1"`
	Size         int    `json:"size" validate:"min=1,max=100"`
}

