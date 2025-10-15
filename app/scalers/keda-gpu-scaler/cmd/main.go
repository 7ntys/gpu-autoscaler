package main

import (
	"context"
	"os"
	"syscall"
	"os/signal"
	"log/slog"
	"github.com/7ntys/gpu-autoscaler/app/scalers/keda-gpu-scaler/internal/scaler"
)

func main() {
	var logger *slog.Logger
	env := os.Getenv("ENV")

	if env == "dev" || env == "" {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
		logger.Warn("Running in dev mode")
	} else {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
		logger.Warn("Running in production mode")
	}

	logger.Info("Getting env vars")
	port := os.Getenv("START_ADDR")
	if port == "" {
		logger.Warn("START_ADDR is not set, using default port :8080")
		port = ":8080"
	}
	logger.Info("Starting server on port", "port", port)

	ctx, cancel := context.WithCancel(context.Background())
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, os.Interrupt, syscall.SIGTERM)
	go func() {
		sig := <-sigc
		logger.Info("Received signal to stop server","signal", sig.String())
		cancel()
	}()
	defer signal.Stop(sigc)

	err := scaler.StartServer(ctx, port, logger)
	if err != nil {
		logger.Error("Error starting server", "error", err)
		os.Exit(1)
	}
}