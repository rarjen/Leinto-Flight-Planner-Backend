package http_test

import (
	"context"
	"encoding/json"
	"golang-clean-architecture/internal/config"
	deliveryhttp "golang-clean-architecture/internal/delivery/http"
	"golang-clean-architecture/internal/entity"
	"golang-clean-architecture/internal/model"
	"golang-clean-architecture/internal/repository"
	"golang-clean-architecture/internal/usecase"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type flightLogTestEnv struct {
	app      *fiber.App
	db       *gorm.DB
	log      *logrus.Logger
	validate *validator.Validate
}

func setupFlightLogTestEnv(t *testing.T) *flightLogTestEnv {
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

	flightLogRepo := repository.NewFlightLogRepository(logger)
	flightLogUC := usecase.NewFlightLogUseCase(db, logger, validate, flightLogRepo)
	flightLogController := deliveryhttp.NewFlightLogController(flightLogUC, logger)

	app.Get("/api/flight-logs", flightLogController.List)
	app.Post("/api/flight-logs", flightLogController.Create)
	app.Get("/api/flight-logs/:flightLogId", flightLogController.Get)
	app.Put("/api/flight-logs/:flightLogId", flightLogController.Update)
	app.Patch("/api/flight-logs/:flightLogId/status", flightLogController.UpdateStatus)
	app.Delete("/api/flight-logs/:flightLogId", flightLogController.Delete)

	return &flightLogTestEnv{
		app:      app,
		db:       db,
		log:      logger,
		validate: validate,
	}
}

func (e *flightLogTestEnv) setupUser(t *testing.T) *entity.User {
	t.Helper()

	username := "pilot_" + uuid.NewString()[:8]
	user := &entity.User{
		ID:    username,
		Token: username,
	}

	t.Cleanup(func() {
		_ = e.db.Where("username = ?", username).Delete(&entity.FlightLog{}).Error
	})

	return user
}

func TestCreateFlightLog(t *testing.T) {
	env := setupFlightLogTestEnv(t)
	user := env.setupUser(t)

	wibLoc := time.FixedZone("WIB", 7*3600)
	localFlightDate := time.Now().In(wibLoc).Add(1 * time.Hour).Truncate(time.Second)
	expectedZulu := localFlightDate.UTC()
	duration := int64(3600)

	requestBody := model.CreateFlightLogRequest{
		Username:       user.ID,
		Origin:         "wiii",
		Destination:    "wadd",
		AircraftType:   "B738",
		FlightDate:     localFlightDate,
		FlightDuration: duration,
	}
	bodyJson, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/flight-logs", strings.NewReader(string(bodyJson)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := env.app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	bytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	// Verify raw JSON serializes flight_date_zulu_time in Zulu (Z) format
	assert.Contains(t, string(bytes), `"flight_date_zulu_time":"`+expectedZulu.Format(time.RFC3339)+`"`)

	responseBody := new(model.WebResponse[model.FlightLogResponse])
	require.NoError(t, json.Unmarshal(bytes, responseBody))

	assert.NotEmpty(t, responseBody.Data.ID)
	assert.Equal(t, user.ID, responseBody.Data.Username)
	assert.Equal(t, "WIII", responseBody.Data.Origin)
	assert.Equal(t, "WADD", responseBody.Data.Destination)
	assert.Equal(t, entity.FlightStatusOnProgress, responseBody.Data.FlightStatus)
	assert.True(t, expectedZulu.Equal(responseBody.Data.FlightDateZuluTime))
	assert.Equal(t, expectedZulu.Unix()+duration, responseBody.Data.ExpiredTime)
	assert.True(t, responseBody.Data.IsActive)
}

func TestGetAndListFlightLogs(t *testing.T) {
	env := setupFlightLogTestEnv(t)
	user := env.setupUser(t)

	now := time.Now().UTC()
	flight1 := &entity.FlightLog{
		ID:                 uuid.New(),
		Username:           user.ID,
		Origin:             "WIII",
		Destination:        "WADD",
		AircraftType:       "B738",
		FlightDate:         now,
		FlightDateZuluTime: now,
		FlightDuration:     5400,
		FlightStatus:       entity.FlightStatusOnProgress,
		ExpiredTime:        now.Unix() + 5400,
		IsActive:           true,
		CreatedAt:          now.Add(-2 * time.Minute),
		CreatedBy:          user.ID,
		ModifiedAt:         now.Add(-2 * time.Minute),
		ModifiedBy:         user.ID,
	}
	flight2 := &entity.FlightLog{
		ID:                 uuid.New(),
		Username:           user.ID,
		Origin:             "WADD",
		Destination:        "WSSS",
		AircraftType:       "A320",
		FlightDate:         now,
		FlightDateZuluTime: now,
		FlightDuration:     7200,
		FlightStatus:       entity.FlightStatusCompleted,
		ExpiredTime:        now.Unix() - 60,
		IsActive:           true,
		CreatedAt:          now.Add(-1 * time.Minute),
		CreatedBy:          user.ID,
		ModifiedAt:         now.Add(-1 * time.Minute),
		ModifiedBy:         user.ID,
	}
	require.NoError(t, env.db.Create(flight1).Error)
	require.NoError(t, env.db.Create(flight2).Error)

	// GET single without any auth header
	getReq := httptest.NewRequest(http.MethodGet, "/api/flight-logs/"+flight1.ID.String(), nil)
	getResp, err := env.app.Test(getReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, getResp.StatusCode)

	// LIST without any auth header or query param (must not panic)
	allReq := httptest.NewRequest(http.MethodGet, "/api/flight-logs", nil)
	allResp, err := env.app.Test(allReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, allResp.StatusCode)

	// LIST with username + flight_status filter
	listReq := httptest.NewRequest(http.MethodGet, "/api/flight-logs?username="+user.ID+"&flight_status=COMPLETED&page=1&size=10", nil)
	listResp, err := env.app.Test(listReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, listResp.StatusCode)

	bytes, err := io.ReadAll(listResp.Body)
	require.NoError(t, err)

	listBody := new(model.WebResponse[[]model.FlightLogResponse])
	require.NoError(t, json.Unmarshal(bytes, listBody))
	assert.Len(t, listBody.Data, 1)
	assert.Equal(t, flight2.ID.String(), listBody.Data[0].ID)
}

func TestCronCompleteExpiredFlights(t *testing.T) {
	env := setupFlightLogTestEnv(t)
	user := env.setupUser(t)

	now := time.Now().UTC()
	deletedAt := now
	deletedBy := user.ID

	expiredOnProgress := &entity.FlightLog{
		ID:                 uuid.New(),
		Username:           user.ID,
		Origin:             "WIII",
		Destination:        "WADD",
		AircraftType:       "B738",
		FlightDate:         now.Add(-3 * time.Hour),
		FlightDateZuluTime: now.Add(-3 * time.Hour),
		FlightDuration:     3600,
		FlightStatus:       entity.FlightStatusOnProgress,
		ExpiredTime:        now.Add(-2 * time.Hour).Unix(),
		IsActive:           true,
		CreatedAt:          now.Add(-3 * time.Hour),
		CreatedBy:          user.ID,
		ModifiedAt:         now.Add(-3 * time.Hour),
		ModifiedBy:         user.ID,
	}
	futureOnProgress := &entity.FlightLog{
		ID:                 uuid.New(),
		Username:           user.ID,
		Origin:             "WADD",
		Destination:        "WSSS",
		AircraftType:       "A320",
		FlightDate:         now,
		FlightDateZuluTime: now,
		FlightDuration:     3600,
		FlightStatus:       entity.FlightStatusOnProgress,
		ExpiredTime:        now.Add(1 * time.Hour).Unix(),
		IsActive:           true,
		CreatedAt:          now.Add(-2 * time.Hour),
		CreatedBy:          user.ID,
		ModifiedAt:         now.Add(-2 * time.Hour),
		ModifiedBy:         user.ID,
	}
	expiredDeleted := &entity.FlightLog{
		ID:                 uuid.New(),
		Username:           user.ID,
		Origin:             "WSSS",
		Destination:        "WMKK",
		AircraftType:       "A320",
		FlightDate:         now.Add(-4 * time.Hour),
		FlightDateZuluTime: now.Add(-4 * time.Hour),
		FlightDuration:     3600,
		FlightStatus:       entity.FlightStatusOnProgress,
		ExpiredTime:        now.Add(-3 * time.Hour).Unix(),
		IsActive:           false,
		DeletedAt:          &deletedAt,
		DeletedBy:          &deletedBy,
		CreatedAt:          now.Add(-4 * time.Hour),
		CreatedBy:          user.ID,
		ModifiedAt:         now.Add(-4 * time.Hour),
		ModifiedBy:         user.ID,
	}

	require.NoError(t, env.db.Create(expiredOnProgress).Error)
	require.NoError(t, env.db.Create(futureOnProgress).Error)
	require.NoError(t, env.db.Create(expiredDeleted).Error)

	flightLogRepo := repository.NewFlightLogRepository(env.log)
	flightLogUC := usecase.NewFlightLogUseCase(env.db, env.log, env.validate, flightLogRepo)

	updated, err := flightLogUC.CompleteExpiredFlights(context.Background())
	require.NoError(t, err)
	assert.GreaterOrEqual(t, updated, int64(1))

	var checkExpired, checkFuture, checkDeleted entity.FlightLog
	require.NoError(t, env.db.Where("id = ?", expiredOnProgress.ID).Take(&checkExpired).Error)
	assert.Equal(t, entity.FlightStatusCompleted, checkExpired.FlightStatus)
	assert.Equal(t, "SYSTEM_CRON", checkExpired.ModifiedBy)

	require.NoError(t, env.db.Where("id = ?", futureOnProgress.ID).Take(&checkFuture).Error)
	assert.Equal(t, entity.FlightStatusOnProgress, checkFuture.FlightStatus)

	require.NoError(t, env.db.Where("id = ?", expiredDeleted.ID).Take(&checkDeleted).Error)
	assert.Equal(t, entity.FlightStatusOnProgress, checkDeleted.FlightStatus)
}

func TestUpdateLastFlightAfterCompleted(t *testing.T) {
	env := setupFlightLogTestEnv(t)
	user := env.setupUser(t)

	now := time.Now().UTC()
	lastFlight := &entity.FlightLog{
		ID:                 uuid.New(),
		Username:           user.ID,
		Origin:             "WIII",
		Destination:        "WADD",
		AircraftType:       "B738",
		FlightDate:         now.Add(-2 * time.Hour),
		FlightDateZuluTime: now.Add(-2 * time.Hour),
		FlightDuration:     3600,
		FlightStatus:       entity.FlightStatusCompleted,
		ExpiredTime:        now.Add(-1 * time.Hour).Unix(),
		IsActive:           true,
		CreatedAt:          now,
		CreatedBy:          user.ID,
		ModifiedAt:         now,
		ModifiedBy:         "SYSTEM_CRON",
	}
	require.NoError(t, env.db.Create(lastFlight).Error)

	statusBody := `{"flight_status":"CANCELLED"}`
	req := httptest.NewRequest(http.MethodPatch, "/api/flight-logs/"+lastFlight.ID.String()+"/status", strings.NewReader(statusBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := env.app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	bytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	responseBody := new(model.WebResponse[model.FlightLogResponse])
	require.NoError(t, json.Unmarshal(bytes, responseBody))
	assert.Equal(t, entity.FlightStatusCancelled, responseBody.Data.FlightStatus)
	assert.Equal(t, user.ID, responseBody.Data.ModifiedBy)
}

func TestUpdatePastFlightForbidden(t *testing.T) {
	env := setupFlightLogTestEnv(t)
	user := env.setupUser(t)

	now := time.Now().UTC()
	olderFlight := &entity.FlightLog{
		ID:                 uuid.New(),
		Username:           user.ID,
		Origin:             "WIII",
		Destination:        "WADD",
		AircraftType:       "B738",
		FlightDate:         now.Add(-4 * time.Hour),
		FlightDateZuluTime: now.Add(-4 * time.Hour),
		FlightDuration:     3600,
		FlightStatus:       entity.FlightStatusCompleted,
		ExpiredTime:        now.Add(-3 * time.Hour).Unix(),
		IsActive:           true,
		CreatedAt:          now.Add(-10 * time.Minute),
		CreatedBy:          user.ID,
		ModifiedAt:         now.Add(-10 * time.Minute),
		ModifiedBy:         user.ID,
	}
	newerFlight := &entity.FlightLog{
		ID:                 uuid.New(),
		Username:           user.ID,
		Origin:             "WADD",
		Destination:        "WSSS",
		AircraftType:       "A320",
		FlightDate:         now,
		FlightDateZuluTime: now,
		FlightDuration:     3600,
		FlightStatus:       entity.FlightStatusOnProgress,
		ExpiredTime:        now.Add(1 * time.Hour).Unix(),
		IsActive:           true,
		CreatedAt:          now,
		CreatedBy:          user.ID,
		ModifiedAt:         now,
		ModifiedBy:         user.ID,
	}
	require.NoError(t, env.db.Create(olderFlight).Error)
	require.NoError(t, env.db.Create(newerFlight).Error)

	// PATCH status on older flight must return 403 Forbidden
	patchReq := httptest.NewRequest(http.MethodPatch, "/api/flight-logs/"+olderFlight.ID.String()+"/status", strings.NewReader(`{"flight_status":"CANCELLED"}`))
	patchReq.Header.Set("Content-Type", "application/json")
	patchResp, err := env.app.Test(patchReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, patchResp.StatusCode)

	// PUT full update on older flight must return 403 Forbidden
	putBody, err := json.Marshal(model.UpdateFlightLogRequest{
		Origin:         "WIII",
		Destination:    "WARR",
		AircraftType:   "B738",
		FlightDate:     now,
		FlightDuration: 3600,
		FlightStatus:   entity.FlightStatusCancelled,
	})
	require.NoError(t, err)

	putReq := httptest.NewRequest(http.MethodPut, "/api/flight-logs/"+olderFlight.ID.String(), strings.NewReader(string(putBody)))
	putReq.Header.Set("Content-Type", "application/json")
	putResp, err := env.app.Test(putReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, putResp.StatusCode)
}

func TestDeleteFlightLog(t *testing.T) {
	env := setupFlightLogTestEnv(t)
	user := env.setupUser(t)

	now := time.Now().UTC()
	flight := &entity.FlightLog{
		ID:                 uuid.New(),
		Username:           user.ID,
		Origin:             "WIII",
		Destination:        "WADD",
		AircraftType:       "B738",
		FlightDate:         now,
		FlightDateZuluTime: now,
		FlightDuration:     3600,
		FlightStatus:       entity.FlightStatusOnProgress,
		ExpiredTime:        now.Add(1 * time.Hour).Unix(),
		IsActive:           true,
		CreatedAt:          now,
		CreatedBy:          user.ID,
		ModifiedAt:         now,
		ModifiedBy:         user.ID,
	}
	require.NoError(t, env.db.Create(flight).Error)

	delReq := httptest.NewRequest(http.MethodDelete, "/api/flight-logs/"+flight.ID.String(), nil)
	delResp, err := env.app.Test(delReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, delResp.StatusCode)

	// Verify soft deleted in DB
	var deleted entity.FlightLog
	require.NoError(t, env.db.Where("id = ?", flight.ID).Take(&deleted).Error)
	assert.NotNil(t, deleted.DeletedAt)
	assert.NotNil(t, deleted.DeletedBy)
	assert.Equal(t, user.ID, *deleted.DeletedBy)
	assert.False(t, deleted.IsActive)

	// Verify GET returns 404 after soft delete
	getReq := httptest.NewRequest(http.MethodGet, "/api/flight-logs/"+flight.ID.String(), nil)
	getResp, err := env.app.Test(getReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, getResp.StatusCode)
}
