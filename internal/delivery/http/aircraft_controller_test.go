package http_test

import (
	"encoding/json"
	"golang-clean-architecture/internal/config"
	deliveryhttp "golang-clean-architecture/internal/delivery/http"
	"golang-clean-architecture/internal/entity"
	"golang-clean-architecture/internal/model"
	"golang-clean-architecture/internal/repository"
	"golang-clean-architecture/internal/seeder"
	"golang-clean-architecture/internal/usecase"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type aircraftTestEnv struct {
	app *fiber.App
	db  *gorm.DB
	log *logrus.Logger
}

func setupAircraftTestEnv(t *testing.T) *aircraftTestEnv {
	t.Helper()

	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("json")
	v.AddConfigPath("../../..")
	require.NoError(t, v.ReadInConfig())

	logger := config.NewLogger(v)
	validate := config.NewValidator(v)
	app := config.NewFiber(v)
	db := config.NewDatabase(v, logger)

	aircraftRepo := repository.NewAircraftRepository(logger)
	aircraftUC := usecase.NewAircraftUseCase(db, logger, validate, aircraftRepo)
	aircraftController := deliveryhttp.NewAircraftController(aircraftUC, logger)

	app.Get("/api/aircrafts", aircraftController.List)
	app.Get("/api/aircrafts/:aircraftId", aircraftController.Get)

	return &aircraftTestEnv{
		app: app,
		db:  db,
		log: logger,
	}
}

func TestSeedAircraftsIdempotent(t *testing.T) {
	env := setupAircraftTestEnv(t)

	require.NoError(t, seeder.SeedAircrafts(env.db, env.log))
	var countFirst int64
	require.NoError(t, env.db.Model(&entity.Aircraft{}).Count(&countFirst).Error)
	assert.GreaterOrEqual(t, countFirst, int64(41))

	// Running seeder a second time must not fail or duplicate records
	require.NoError(t, seeder.SeedAircrafts(env.db, env.log))
	var countSecond int64
	require.NoError(t, env.db.Model(&entity.Aircraft{}).Count(&countSecond).Error)
	assert.Equal(t, countFirst, countSecond)

	var b738 entity.Aircraft
	require.NoError(t, env.db.Where("icao_name = ?", "B738").Take(&b738).Error)
	assert.Equal(t, "Boeing", b738.Manufacture)
	assert.Equal(t, "737-800", b738.Type)
	assert.Equal(t, 37000, b738.CruiseAlt)
	assert.Equal(t, 453, b738.CruiseSpeed)

	var a20n entity.Aircraft
	require.NoError(t, env.db.Where("icao_name = ?", "A20N").Take(&a20n).Error)
	assert.Equal(t, "Airbus", a20n.Manufacture)
	assert.Equal(t, "A320neo", a20n.Type)
	assert.Equal(t, 37000, a20n.CruiseAlt)
	assert.Equal(t, 450, a20n.CruiseSpeed)
}

func TestListAndSearchAircrafts(t *testing.T) {
	env := setupAircraftTestEnv(t)
	require.NoError(t, seeder.SeedAircrafts(env.db, env.log))

	// List all (size=50)
	allReq := httptest.NewRequest(http.MethodGet, "/api/aircrafts?page=1&size=50", nil)
	allResp, err := env.app.Test(allReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, allResp.StatusCode)

	allBytes, err := io.ReadAll(allResp.Body)
	require.NoError(t, err)
	allBody := new(model.WebResponse[[]model.AircraftResponse])
	require.NoError(t, json.Unmarshal(allBytes, allBody))
	require.NotNil(t, allBody.Paging)
	assert.GreaterOrEqual(t, allBody.Paging.TotalItem, int64(41))

	// Filter by manufacture=Airbus
	airbusReq := httptest.NewRequest(http.MethodGet, "/api/aircrafts?manufacture=Airbus&page=1&size=50", nil)
	airbusResp, err := env.app.Test(airbusReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, airbusResp.StatusCode)

	airbusBytes, err := io.ReadAll(airbusResp.Body)
	require.NoError(t, err)
	airbusBody := new(model.WebResponse[[]model.AircraftResponse])
	require.NoError(t, json.Unmarshal(airbusBytes, airbusBody))
	assert.NotEmpty(t, airbusBody.Data)
	for _, a := range airbusBody.Data {
		assert.Equal(t, "Airbus", a.Manufacture)
	}

	// Search keyword "Dreamliner" -> B788, B789, B78X
	dreamReq := httptest.NewRequest(http.MethodGet, "/api/aircrafts?search=Dreamliner&page=1&size=20", nil)
	dreamResp, err := env.app.Test(dreamReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, dreamResp.StatusCode)

	dreamBytes, err := io.ReadAll(dreamResp.Body)
	require.NoError(t, err)
	dreamBody := new(model.WebResponse[[]model.AircraftResponse])
	require.NoError(t, json.Unmarshal(dreamBytes, dreamBody))

	icaoCodes := make([]string, 0, len(dreamBody.Data))
	for _, a := range dreamBody.Data {
		icaoCodes = append(icaoCodes, a.IcaoName)
	}
	assert.ElementsMatch(t, []string{"B788", "B789", "B78X"}, icaoCodes)
}

func TestGetAircraftByIDAndIcao(t *testing.T) {
	env := setupAircraftTestEnv(t)
	require.NoError(t, seeder.SeedAircrafts(env.db, env.log))

	// Case-insensitive ICAO lookup
	icaoReq := httptest.NewRequest(http.MethodGet, "/api/aircrafts/b738", nil)
	icaoResp, err := env.app.Test(icaoReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, icaoResp.StatusCode)

	icaoBytes, err := io.ReadAll(icaoResp.Body)
	require.NoError(t, err)
	icaoBody := new(model.WebResponse[model.AircraftResponse])
	require.NoError(t, json.Unmarshal(icaoBytes, icaoBody))
	assert.Equal(t, "B738", icaoBody.Data.IcaoName)
	assert.NotEmpty(t, icaoBody.Data.ID)

	// UUID lookup
	uuidReq := httptest.NewRequest(http.MethodGet, "/api/aircrafts/"+icaoBody.Data.ID, nil)
	uuidResp, err := env.app.Test(uuidReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, uuidResp.StatusCode)

	uuidBytes, err := io.ReadAll(uuidResp.Body)
	require.NoError(t, err)
	uuidBody := new(model.WebResponse[model.AircraftResponse])
	require.NoError(t, json.Unmarshal(uuidBytes, uuidBody))
	assert.Equal(t, icaoBody.Data.ID, uuidBody.Data.ID)
	assert.Equal(t, "B738", uuidBody.Data.IcaoName)

	// Unknown aircraft -> 404 Not Found
	notFoundReq := httptest.NewRequest(http.MethodGet, "/api/aircrafts/ZZZZ", nil)
	notFoundResp, err := env.app.Test(notFoundReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, notFoundResp.StatusCode)
}
