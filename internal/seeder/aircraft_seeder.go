package seeder

import (
	"golang-clean-architecture/internal/entity"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func ModernAircrafts() []entity.Aircraft {
	return []entity.Aircraft{
		// Airbus (14)
		{IcaoName: "A221", Manufacture: "Airbus", Type: "A220-100", CruiseAlt: 39000, CruiseSpeed: 447},
		{IcaoName: "A223", Manufacture: "Airbus", Type: "A220-300", CruiseAlt: 39000, CruiseSpeed: 447},
		{IcaoName: "A319", Manufacture: "Airbus", Type: "A319ceo", CruiseAlt: 37000, CruiseSpeed: 447},
		{IcaoName: "A19N", Manufacture: "Airbus", Type: "A319neo", CruiseAlt: 37000, CruiseSpeed: 450},
		{IcaoName: "A320", Manufacture: "Airbus", Type: "A320ceo", CruiseAlt: 37000, CruiseSpeed: 447},
		{IcaoName: "A20N", Manufacture: "Airbus", Type: "A320neo", CruiseAlt: 37000, CruiseSpeed: 450},
		{IcaoName: "A321", Manufacture: "Airbus", Type: "A321ceo", CruiseAlt: 37000, CruiseSpeed: 447},
		{IcaoName: "A21N", Manufacture: "Airbus", Type: "A321neo", CruiseAlt: 37000, CruiseSpeed: 450},
		{IcaoName: "A332", Manufacture: "Airbus", Type: "A330-200", CruiseAlt: 39000, CruiseSpeed: 470},
		{IcaoName: "A333", Manufacture: "Airbus", Type: "A330-300", CruiseAlt: 39000, CruiseSpeed: 470},
		{IcaoName: "A339", Manufacture: "Airbus", Type: "A330-900neo", CruiseAlt: 40000, CruiseSpeed: 475},
		{IcaoName: "A359", Manufacture: "Airbus", Type: "A350-900", CruiseAlt: 41000, CruiseSpeed: 488},
		{IcaoName: "A35K", Manufacture: "Airbus", Type: "A350-1000", CruiseAlt: 41000, CruiseSpeed: 488},
		{IcaoName: "A388", Manufacture: "Airbus", Type: "A380-800", CruiseAlt: 40000, CruiseSpeed: 488},

		// Boeing (11)
		{IcaoName: "B737", Manufacture: "Boeing", Type: "737-700", CruiseAlt: 37000, CruiseSpeed: 450},
		{IcaoName: "B738", Manufacture: "Boeing", Type: "737-800", CruiseAlt: 37000, CruiseSpeed: 453},
		{IcaoName: "B739", Manufacture: "Boeing", Type: "737-900ER", CruiseAlt: 37000, CruiseSpeed: 453},
		{IcaoName: "B38M", Manufacture: "Boeing", Type: "737 MAX 8", CruiseAlt: 37000, CruiseSpeed: 453},
		{IcaoName: "B39M", Manufacture: "Boeing", Type: "737 MAX 9", CruiseAlt: 37000, CruiseSpeed: 453},
		{IcaoName: "B772", Manufacture: "Boeing", Type: "777-200ER", CruiseAlt: 39000, CruiseSpeed: 482},
		{IcaoName: "B77W", Manufacture: "Boeing", Type: "777-300ER", CruiseAlt: 39000, CruiseSpeed: 482},
		{IcaoName: "B788", Manufacture: "Boeing", Type: "787-8 Dreamliner", CruiseAlt: 41000, CruiseSpeed: 488},
		{IcaoName: "B789", Manufacture: "Boeing", Type: "787-9 Dreamliner", CruiseAlt: 41000, CruiseSpeed: 488},
		{IcaoName: "B78X", Manufacture: "Boeing", Type: "787-10 Dreamliner", CruiseAlt: 41000, CruiseSpeed: 488},
		{IcaoName: "B748", Manufacture: "Boeing", Type: "747-8", CruiseAlt: 41000, CruiseSpeed: 493},

		// Regional Jets & Turboprops (9)
		{IcaoName: "AT76", Manufacture: "ATR", Type: "ATR 72-600", CruiseAlt: 20000, CruiseSpeed: 275},
		{IcaoName: "AT46", Manufacture: "ATR", Type: "ATR 42-600", CruiseAlt: 20000, CruiseSpeed: 275},
		{IcaoName: "DH8D", Manufacture: "De Havilland Canada", Type: "Dash 8-400 (Q400)", CruiseAlt: 25000, CruiseSpeed: 360},
		{IcaoName: "E175", Manufacture: "Embraer", Type: "E175", CruiseAlt: 37000, CruiseSpeed: 447},
		{IcaoName: "E190", Manufacture: "Embraer", Type: "E190", CruiseAlt: 37000, CruiseSpeed: 447},
		{IcaoName: "E290", Manufacture: "Embraer", Type: "E190-E2", CruiseAlt: 39000, CruiseSpeed: 470},
		{IcaoName: "E295", Manufacture: "Embraer", Type: "E195-E2", CruiseAlt: 39000, CruiseSpeed: 470},
		{IcaoName: "CRJ9", Manufacture: "Bombardier", Type: "CRJ900", CruiseAlt: 37000, CruiseSpeed: 447},
		{IcaoName: "C919", Manufacture: "COMAC", Type: "C919", CruiseAlt: 37000, CruiseSpeed: 450},

		// Modern Business & General Aviation (7)
		{IcaoName: "C172", Manufacture: "Cessna", Type: "172 Skyhawk", CruiseAlt: 8000, CruiseSpeed: 122},
		{IcaoName: "C208", Manufacture: "Cessna", Type: "208B Grand Caravan EX", CruiseAlt: 10000, CruiseSpeed: 185},
		{IcaoName: "SR22", Manufacture: "Cirrus", Type: "SR22T", CruiseAlt: 12000, CruiseSpeed: 183},
		{IcaoName: "PC12", Manufacture: "Pilatus", Type: "PC-12 NGX", CruiseAlt: 28000, CruiseSpeed: 290},
		{IcaoName: "C56X", Manufacture: "Cessna", Type: "Citation XLS+", CruiseAlt: 43000, CruiseSpeed: 441},
		{IcaoName: "GL7T", Manufacture: "Bombardier", Type: "Global 7500", CruiseAlt: 45000, CruiseSpeed: 488},
		{IcaoName: "G650", Manufacture: "Gulfstream", Type: "G650ER", CruiseAlt: 45000, CruiseSpeed: 516},
	}
}

func SeedAircrafts(db *gorm.DB, log *logrus.Logger) error {
	now := time.Now().UTC()
	aircrafts := ModernAircrafts()
	for i := range aircrafts {
		aircrafts[i].ID = uuid.New()
		aircrafts[i].CreatedAt = now
		aircrafts[i].ModifiedAt = now
	}

	result := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "icao_name"}},
		DoNothing: true,
	}).Create(&aircrafts)
	if result.Error != nil {
		if log != nil {
			log.WithError(result.Error).Error("failed to seed aircrafts")
		}
		return result.Error
	}

	if log != nil {
		log.Infof("Aircraft seeder completed: %d new aircraft(s) inserted (total seed list: %d)", result.RowsAffected, len(aircrafts))
	}
	return nil
}
