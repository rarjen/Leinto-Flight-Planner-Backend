package main

import (
	"golang-clean-architecture/internal/config"
	"golang-clean-architecture/internal/seeder"
)

func main() {
	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)

	if err := seeder.SeedAircrafts(db, log); err != nil {
		log.Fatalf("Seeding aircrafts failed: %v", err)
	}
}
