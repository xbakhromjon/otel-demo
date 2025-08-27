package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"otel-demo/internal/api"
	"otel-demo/internal/config"
	"otel-demo/internal/database"
	"otel-demo/internal/observability"
	"otel-demo/internal/service"

	"github.com/sirupsen/logrus"
)

const (
	serviceName    = "otel-demo"
	serviceVersion = "1.0.0"
)

func main() {
	cfg := config.Load()

	_, _, cleanup, err := observability.Init(serviceName, serviceVersion, cfg.JaegerURL, cfg.LogLevel)
	if err != nil {
		logrus.WithError(err).Fatal("Failed to initialize observability")
	}
	defer cleanup()

	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		logrus.WithError(err).Fatal("Failed to connect to database")
	}
	defer db.Close()

	userService, err := service.NewUserService(db)
	if err != nil {
		logrus.WithError(err).Fatal("Failed to create user service")
	}

	externalAPIService, err := service.NewExternalAPIService(cfg.ExternalAPIURL, cfg.APITimeout)
	if err != nil {
		logrus.WithError(err).Fatal("Failed to create external API service")
	}

	handlers, err := api.NewHandlers(userService, externalAPIService)
	if err != nil {
		logrus.WithError(err).Fatal("Failed to create handlers")
	}

	middleware, err := api.NewMiddleware()
	if err != nil {
		logrus.WithError(err).Fatal("Failed to create middleware")
	}

	router := api.SetupRoutes(handlers, middleware)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logrus.WithFields(logrus.Fields{
			"port":        cfg.Port,
			"environment": cfg.Environment,
			"service":     serviceName,
			"version":     serviceVersion,
		}).Info("Starting HTTP server")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.WithError(err).Fatal("Failed to start server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logrus.WithError(err).Error("Server forced to shutdown")
		return
	}

	logrus.Info("Server gracefully stopped")
}