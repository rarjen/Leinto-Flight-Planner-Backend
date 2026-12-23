package route

import (
	"golang-clean-architecture/internal/delivery/http"

	"github.com/gofiber/fiber/v2"
)

type RouteConfig struct {
	App                 *fiber.App
	UserController      *http.UserController
	ContactController   *http.ContactController
	AddressController   *http.AddressController
	FlightLogController *http.FlightLogController
	AircraftController  *http.AircraftController
	AuthMiddleware      fiber.Handler
}

func (c *RouteConfig) Setup() {
	c.SetupGuestRoute()
	c.SetupAuthRoute()
}

func (c *RouteConfig) SetupGuestRoute() {
	c.App.Post("/api/users", c.UserController.Register)
	c.App.Post("/api/users/_login", c.UserController.Login)

	if c.FlightLogController != nil {
		c.App.Get("/api/flight-logs", c.FlightLogController.List)
		c.App.Post("/api/flight-logs", c.FlightLogController.Create)
		c.App.Get("/api/flight-logs/:flightLogId", c.FlightLogController.Get)
		c.App.Put("/api/flight-logs/:flightLogId", c.FlightLogController.Update)
		c.App.Patch("/api/flight-logs/:flightLogId/status", c.FlightLogController.UpdateStatus)
		c.App.Delete("/api/flight-logs/:flightLogId", c.FlightLogController.Delete)
	}

	if c.AircraftController != nil {
		c.App.Get("/api/aircrafts", c.AircraftController.List)
		c.App.Get("/api/aircrafts/:aircraftId", c.AircraftController.Get)
	}
}

func (c *RouteConfig) SetupAuthRoute() {
	// c.App.Use(c.AuthMiddleware)
	// c.App.Delete("/api/users", c.UserController.Logout)
	// c.App.Patch("/api/users/_current", c.UserController.Update)
	// c.App.Get("/api/users/_current", c.UserController.Current)
}
