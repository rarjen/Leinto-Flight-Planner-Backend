package http

import (
	"golang-clean-architecture/internal/delivery/http/middleware"
	"golang-clean-architecture/internal/model"
	"golang-clean-architecture/internal/usecase"
	"math"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type FlightLogController struct {
	UseCase *usecase.FlightLogUseCase
	Log     *logrus.Logger
}

func NewFlightLogController(useCase *usecase.FlightLogUseCase, log *logrus.Logger) *FlightLogController {
	return &FlightLogController{
		UseCase: useCase,
		Log:     log,
	}
}

func (c *FlightLogController) resolveUsername(ctx *fiber.Ctx, bodyUsername string) string {
	if auth := middleware.GetUser(ctx); auth != nil && auth.ID != "" {
		return auth.ID
	}
	if bodyUsername != "" {
		return bodyUsername
	}
	if queryUsername := ctx.Query("username", ""); queryUsername != "" {
		return queryUsername
	}
	return ctx.Get("X-Username", "")
}

func (c *FlightLogController) Create(ctx *fiber.Ctx) error {
	request := new(model.CreateFlightLogRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.WithError(err).Warn("error parsing create flight log request body")
		return fiber.ErrBadRequest
	}
	request.Username = c.resolveUsername(ctx, request.Username)

	response, err := c.UseCase.Create(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Warn("error creating flight log")
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.FlightLogResponse]{Data: response})
}

func (c *FlightLogController) List(ctx *fiber.Ctx) error {
	request := &model.SearchFlightLogRequest{
		Username:     c.resolveUsername(ctx, ""),
		Origin:       ctx.Query("origin", ""),
		Destination:  ctx.Query("destination", ""),
		AircraftType: ctx.Query("aircraft_type", ""),
		FlightStatus: ctx.Query("flight_status", ""),
		Page:         ctx.QueryInt("page", 1),
		Size:         ctx.QueryInt("size", 10),
	}

	responses, stats, total, err := c.UseCase.Search(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Warn("error listing flight logs")
		return err
	}

	paging := &model.PageMetadata{
		Page:      request.Page,
		Size:      request.Size,
		TotalItem: total,
		TotalPage: int64(math.Ceil(float64(total) / float64(request.Size))),
	}

	return ctx.JSON(model.FlightLogListResponse{
		Data:       responses,
		Statistics: stats,
		Paging:     paging,
	})
}

func (c *FlightLogController) Get(ctx *fiber.Ctx) error {
	request := &model.GetFlightLogRequest{
		Username: c.resolveUsername(ctx, ""),
		ID:       ctx.Params("flightLogId"),
	}

	response, err := c.UseCase.Get(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Warn("error getting flight log")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.FlightLogResponse]{Data: response})
}

func (c *FlightLogController) Update(ctx *fiber.Ctx) error {
	request := new(model.UpdateFlightLogRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.WithError(err).Warn("error parsing update flight log request body")
		return fiber.ErrBadRequest
	}

	request.Username = c.resolveUsername(ctx, request.Username)
	request.ID = ctx.Params("flightLogId")

	response, err := c.UseCase.Update(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Warn("error updating flight log")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.FlightLogResponse]{Data: response})
}

func (c *FlightLogController) UpdateStatus(ctx *fiber.Ctx) error {
	request := new(model.UpdateFlightLogStatusRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.WithError(err).Warn("error parsing update flight log status request body")
		return fiber.ErrBadRequest
	}

	request.Username = c.resolveUsername(ctx, request.Username)
	request.ID = ctx.Params("flightLogId")

	response, err := c.UseCase.UpdateStatus(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Warn("error updating flight log status")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.FlightLogResponse]{Data: response})
}

func (c *FlightLogController) Delete(ctx *fiber.Ctx) error {
	request := &model.DeleteFlightLogRequest{
		Username: c.resolveUsername(ctx, ""),
		ID:       ctx.Params("flightLogId"),
	}

	if err := c.UseCase.Delete(ctx.UserContext(), request); err != nil {
		c.Log.WithError(err).Warn("error deleting flight log")
		return err
	}

	return ctx.JSON(model.WebResponse[bool]{Data: true})
}
