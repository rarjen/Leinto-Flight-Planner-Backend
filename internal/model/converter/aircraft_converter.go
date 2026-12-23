package converter

import (
	"golang-clean-architecture/internal/entity"
	"golang-clean-architecture/internal/model"
)

func AircraftToResponse(aircraft *entity.Aircraft) *model.AircraftResponse {
	return &model.AircraftResponse{
		ID:          aircraft.ID.String(),
		IcaoName:    aircraft.IcaoName,
		Manufacture: aircraft.Manufacture,
		Type:        aircraft.Type,
		CruiseAlt:   aircraft.CruiseAlt,
		CruiseSpeed: aircraft.CruiseSpeed,
		CreatedAt:   aircraft.CreatedAt,
		ModifiedAt:  aircraft.ModifiedAt,
	}
}
