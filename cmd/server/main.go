package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/YagodinArtem/metric_collector.git/internal"
	"github.com/YagodinArtem/metric_collector.git/internal/config"
)

func main() {
	err := RunServer()
	if err != nil {
		slog.Error("startup critical error", "error", err)
		os.Exit(1)
	}
}

func RunServer() error {

	cfg, configLoadErr := config.BuildServerConfig()

	if cfg == nil || configLoadErr != nil {
		return fmt.Errorf("server config loading error: %w", configLoadErr)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	router := internal.BuildRouter(internal.BuildMemStorageService())

	slog.Info("server is running on", "address", cfg.Address)
	err := http.ListenAndServe(cfg.Address, router)

	if err != nil {
		slog.Error("error caught when running server", "error", err)
		return err
	}

	return nil
}
