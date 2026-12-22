package main

import (
	"context"
	"os/signal"
	"syscall"

	"stocky/pkg/common"
	"stocky/pkg/server"
	"stocky/pkg/services"
	"stocky/pkg/services/corporate"
	"stocky/pkg/services/portfolio"
	"stocky/pkg/services/price"
	"stocky/pkg/services/reward"

	"github.com/sirupsen/logrus"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	config := common.GetConfig()
	common.SetupLogger(config.LogLevel)

	db, err := common.ConnectDatabase(ctx, config.DatabaseURL)
	if err != nil {
		logrus.WithError(err).Fatal("database connection failed")
	}
	defer db.Close()

	prices := price.NewService(db, price.NewRandomProvider(), config.PriceRefreshInterval)
	go prices.StartScheduler(ctx)

	registry := services.NewRegistry()
	registry.Add(reward.NewHandler(reward.NewService(db, prices)))
	registry.Add(portfolio.NewHandler(portfolio.NewService(db, prices)))
	registry.Add(corporate.NewHandler(corporate.NewService(db)))

	if err := server.Run(ctx, config.Port, registry); err != nil {
		logrus.WithError(err).Error("server stopped with error")
	}
}
