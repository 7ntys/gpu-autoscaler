package main

import (
	"context"
	"fmt"
	"os"
	"syscall"
	"os/signal"
	"github.com/7ntys/gpu-autoscaler/scalers/keda-gpu-scaler/internal/scaler"
)

func main() {
	fmt.Println("Getting env vars")
	port := os.Getenv("START_ADDR")
	if port == "" {
		fmt.Println("START_ADDR is not set, using default port :8080")
		port = ":8080"
	}
	fmt.Println("Starting server on port", port)

	ctx, cancel := context.WithCancel(context.Background())
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, os.Interrupt, os.Kill, syscall.SIGTERM)
	go func() {
		<-sigc
		cancel()
	}()
	defer signal.Stop(sigc)

	err := scaler.StartServer(ctx, port)
	if err != nil {
		fmt.Println("Error starting server", err)
		os.Exit(1)
	}
}