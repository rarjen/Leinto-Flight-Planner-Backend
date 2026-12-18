package cron

import (
	"context"
	"golang-clean-architecture/internal/usecase"
	"time"

	"github.com/sirupsen/logrus"
)

type FlightLogCron struct {
	UseCase  *usecase.FlightLogUseCase
	Log      *logrus.Logger
	Interval time.Duration
}

func NewFlightLogCron(useCase *usecase.FlightLogUseCase, log *logrus.Logger, interval time.Duration) *FlightLogCron {
	if interval <= 0 {
		interval = 60 * time.Second
	}
	return &FlightLogCron{
		UseCase:  useCase,
		Log:      log,
		Interval: interval,
	}
}

func (c *FlightLogCron) Start(ctx context.Context) {
	c.Log.Infof("Starting flight log auto-complete cron with interval %s", c.Interval)

	// Run once on startup so already-expired flights are updated promptly.
	c.runOnce(ctx)

	ticker := time.NewTicker(c.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			c.Log.Info("Stopping flight log auto-complete cron")
			return
		case <-ticker.C:
			c.runOnce(ctx)
		}
	}
}

func (c *FlightLogCron) runOnce(ctx context.Context) {
	if _, err := c.UseCase.CompleteExpiredFlights(ctx); err != nil {
		c.Log.WithError(err).Error("flight log auto-complete cron execution failed")
	}
}

