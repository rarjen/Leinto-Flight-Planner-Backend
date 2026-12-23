package http

import (
	"golang-clean-architecture/internal/model"
	"golang-clean-architecture/internal/usecase"
	"math"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type AircraftController struct {
	UseCase *usecase.AircraftUseCase
	Log     *logrus.Logger
}

func NewAircraftController(useCase *usecase.AircraftUseCase, log *logrus.Logger) *AircraftController {
	return &AircraftController{
		UseCase: useCase,
		Log:     log,
	}
}

func (c *AircraftController) List(ctx *fiber.Ctx) error {
	request := &model.SearchAircraftRequest{
		Search:      ctx.Query("search", ""),
		IcaoName:    ctx.Query("icao_name", ""),
		Manufacture: ctx.Query("manufacture", ""),
		Type:        ctx.Query("type", ""),
		Page:        ctx.QueryInt("page", 1),
		Size:        ctx.QueryInt("size", 20),
	}

	responses, total, err := c.UseCase.Search(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Warn("error listing aircrafts")
		return err
	}

	paging := &model.PageMetadata{
		Page:      request.Page,
		Size:      request.Size,
		TotalItem: total,
		TotalPage: int64(math.Ceil(float64(total) / float64(request.Size))),
	}

	return ctx.JSON(model.WebResponse[[]model.AircraftResponse]{
		Data:   responses,
		Paging: paging,
	})
}

func (c *AircraftController) Get(ctx *fiber.Ctx) error {
	request := &model.GetAircraftRequest{
		ID: ctx.Params("aircraftId"),
	}

	response, err := c.UseCase.Get(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Warn("error getting aircraft")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.AircraftResponse]{Data: response})
}
