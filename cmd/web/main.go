package main

import (
	"context"
	"fmt"
	"golang-clean-architecture/internal/config"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)
	validate := config.NewValidator(viperConfig)
	app := config.NewFiber(viperConfig)
	// producer := config.NewKafkaProducer(viperConfig, log)

	// Inisialisasi RabbitMQ Connection & Channel
	// rabbitConn := config.NewRabbitMQConnection(viperConfig, log)
	// defer rabbitConn.Close()

	// rabbitCh := config.NewRabbitMQChannel(rabbitConn, log)
	// defer rabbitCh.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	config.Bootstrap(&config.BootstrapConfig{
		Ctx:      ctx,
		DB:       db,
		App:      app,
		Log:      log,
		Validate: validate,
		Config:   viperConfig,
		// Producer: producer,
		// RabbitCh: rabbitCh,
	})

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		s := <-sigCh
		log.Infof("Received shutdown signal: %s", s)
		cancel()
		if err := app.Shutdown(); err != nil {
			log.WithError(err).Error("Error shutting down Fiber server")
		}
	}()

	webPort := viperConfig.GetInt("web.port")
	err := app.Listen(fmt.Sprintf(":%d", webPort))
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
