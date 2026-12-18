package converter

import (
	"golang-clean-architecture/internal/entity"
	"golang-clean-architecture/internal/model"
)

func FlightLogToResponse(flightLog *entity.FlightLog) *model.FlightLogResponse {
	return &model.FlightLogResponse{
		ID:                 flightLog.ID.String(),
		Username:           flightLog.Username,
		Origin:             flightLog.Origin,
		Destination:        flightLog.Destination,
		AircraftType:       flightLog.AircraftType,
		FlightDate:         flightLog.FlightDate,
		FlightDateZuluTime: flightLog.FlightDateZuluTime.UTC(),
		FlightDuration:     flightLog.FlightDuration,
		FlightStatus:       flightLog.FlightStatus,
		ExpiredTime:        flightLog.ExpiredTime,
		IsActive:           flightLog.IsActive,
		CreatedAt:          flightLog.CreatedAt,
		CreatedBy:          flightLog.CreatedBy,
		ModifiedAt:         flightLog.ModifiedAt,
		ModifiedBy:         flightLog.ModifiedBy,
	}
}

