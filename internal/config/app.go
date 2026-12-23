package config

import (
	"context"
	"golang-clean-architecture/internal/delivery/cron"
	"golang-clean-architecture/internal/delivery/http"
	"golang-clean-architecture/internal/delivery/http/middleware"
	"golang-clean-architecture/internal/delivery/http/route"
	"golang-clean-architecture/internal/repository"
	"golang-clean-architecture/internal/seeder"
	"golang-clean-architecture/internal/usecase"
	"time"

	gatewayMessaging "golang-clean-architecture/internal/gateway/messaging"

	"github.com/IBM/sarama"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	Ctx      context.Context
	DB       *gorm.DB
	App      *fiber.App
	Log      *logrus.Logger
	Validate *validator.Validate
	Config   *viper.Viper
	Producer sarama.SyncProducer
	RabbitCh *amqp.Channel
}

func Bootstrap(config *BootstrapConfig) {
	// 1. Setup Repositories (Database GORM)
	userRepository := repository.NewUserRepository(config.Log)
	contactRepository := repository.NewContactRepository(config.Log)
	addressRepository := repository.NewAddressRepository(config.Log)
	flightLogRepository := repository.NewFlightLogRepository(config.Log)
	aircraftRepository := repository.NewAircraftRepository(config.Log)

	// 2. Setup Messaging Producers (RabbitMQ)
	var userProducer *gatewayMessaging.UserProducer

	if config.RabbitCh != nil {
		userProducer = gatewayMessaging.NewUserProducer(config.RabbitCh, config.Log)
	}

	// 3. Setup Use Cases
	userUseCase := usecase.NewUserUseCase(config.DB, config.Log, config.Validate, userRepository, userProducer)
	contactUseCase := usecase.NewContactUseCase(config.DB, config.Log, config.Validate, contactRepository)
	addressUseCase := usecase.NewAddressUseCase(config.DB, config.Log, config.Validate, contactRepository, addressRepository)
	flightLogUseCase := usecase.NewFlightLogUseCase(config.DB, config.Log, config.Validate, flightLogRepository)
	aircraftUseCase := usecase.NewAircraftUseCase(config.DB, config.Log, config.Validate, aircraftRepository)

	// 4. Setup HTTP Controllers & Middlewares
	userController := http.NewUserController(userUseCase, config.Log)
	contactController := http.NewContactController(contactUseCase, config.Log)
	addressController := http.NewAddressController(addressUseCase, config.Log)
	flightLogController := http.NewFlightLogController(flightLogUseCase, config.Log)
	aircraftController := http.NewAircraftController(aircraftUseCase, config.Log)

	authMiddleware := middleware.NewAuth(userUseCase)

	routeConfig := route.RouteConfig{
		App:                 config.App,
		UserController:      userController,
		ContactController:   contactController,
		AddressController:   addressController,
		FlightLogController: flightLogController,
		AircraftController:  aircraftController,
		AuthMiddleware:      authMiddleware,
	}
	routeConfig.Setup()

	// 5. Run Idempotent Seeders
	seederEnabled := true
	if config.Config != nil && config.Config.IsSet("seeder.aircraft.enabled") {
		seederEnabled = config.Config.GetBool("seeder.aircraft.enabled")
	}
	if seederEnabled && config.Ctx != nil {
		if err := seeder.SeedAircrafts(config.DB, config.Log); err != nil {
			config.Log.WithError(err).Error("Aircraft seeder failed on startup (ensure migrations are applied)")
		}
	}

	// 6. Setup & Run Background Cron Jobs
	cronEnabled := true
	if config.Config != nil && config.Config.IsSet("cron.flight_log.enabled") {
		cronEnabled = config.Config.GetBool("cron.flight_log.enabled")
	}
	if cronEnabled && config.Ctx != nil {
		intervalSeconds := 60
		if config.Config != nil && config.Config.IsSet("cron.flight_log.interval_seconds") {
			intervalSeconds = config.Config.GetInt("cron.flight_log.interval_seconds")
		}
		flightLogCron := cron.NewFlightLogCron(flightLogUseCase, config.Log, time.Duration(intervalSeconds)*time.Second)
		go flightLogCron.Start(config.Ctx)
	}

	// 5. Setup & Run RabbitMQ Consumers (Background Workers)
	// if config.RabbitCh != nil {
	// 	userConsumer := deliveryMessaging.NewUserConsumer(config.RabbitCh, config.Log)
	// 	go userConsumer.Listen(context.Background(), func(event *model.UserEvent) error {
	// 		config.Log.Infof("Processing event from Bootstrap: %+v", event)
	// 		// Logika worker
	// 		return nil
	// 	})
	// }
}
