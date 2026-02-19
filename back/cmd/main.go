package main

import (
	"context"
	"trip-planner/internal/config"
	"trip-planner/internal/service"
	"trip-planner/pkg/logs"
	"trip-planner/pkg/postgres"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

func main() {
	ctx := context.Background()
	defer ctx.Done()

	logger := logs.NewLogger(false)

	cfg, err := config.NewConfig()
	if err != nil {
		logger.Fatal(err)
	}

	db, err := postgres.Connect(ctx, cfg.Postgres)
	if err != nil {
		logger.Fatal(err)
	}
	log.Info("Postgres successfully connected")

	svc := service.NewService(db, logger)

	router := echo.New()

	api := router.Group("api")

	api.POST("/trips", svc.CreateTrip)
	api.GET("/trips/:id", svc.GetTrip)
	api.PATCH("/trips/:id", svc.UpdateTrip)
	api.DELETE("/trips/:id", svc.DeleteTrip)
	api.GET("/trips", svc.ListTrips)

	router.Logger.Fatal(router.Start(":" + cfg.GetWebPort()))
}
