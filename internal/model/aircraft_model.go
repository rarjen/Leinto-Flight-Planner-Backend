package model

import "time"

type AircraftResponse struct {
	ID          string    `json:"id"`
	IcaoName    string    `json:"icao_name"`
	Manufacture string    `json:"manufacture"`
	Type        string    `json:"type"`
	CruiseAlt   int       `json:"cruise_alt"`
	CruiseSpeed int       `json:"cruise_speed"`
	CreatedAt   time.Time `json:"created_at"`
	ModifiedAt  time.Time `json:"modified_at"`
}

type SearchAircraftRequest struct {
	Search      string `json:"search" validate:"max=150"`
	IcaoName    string `json:"icao_name" validate:"max=10"`
	Manufacture string `json:"manufacture" validate:"max=100"`
	Type        string `json:"type" validate:"max=150"`
	Page        int    `json:"page" validate:"min=1"`
	Size        int    `json:"size" validate:"min=1,max=100"`
}

type GetAircraftRequest struct {
	ID string `json:"-" validate:"required,max=100"`
}
