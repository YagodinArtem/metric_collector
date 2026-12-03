package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/YagodinArtem/metric_collector.git/internal"
	"github.com/YagodinArtem/metric_collector.git/internal/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	err := RunServer()
	if err != nil {
		slog.Error("startup critical error", "error", err)
		os.Exit(1)
	}
}

func RunServer() error {

	loggerCfg := zap.NewProductionConfig()
	loggerCfg.Encoding = "console"                                         // Вместо сплошного JSON выведет аккуратные колонки с цветом
	loggerCfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder        // Нормальная дата вместо Unix timestamp
	loggerCfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder // Цветной INFO / ERROR
	loggerCfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)

	logger, err := loggerCfg.Build()

	if err != nil {
		return err
	}

	zap.ReplaceGlobals(logger)

	cfg, configLoadErr := config.BuildServerConfig()

	if cfg == nil || configLoadErr != nil {
		return fmt.Errorf("server config loading error: %w", configLoadErr)
	}

	router, err := internal.BuildRouter(internal.BuildMemStorageService())

	if err != nil {
		zap.S().Fatal("unable to build router, fatal", "error", err)
	}

	zap.S().Info("server is running on ", "address ", cfg.Address)
	err = http.ListenAndServe(cfg.Address, router)

	if err != nil {
		zap.S().Error("error caught when running server", "error", err)
		return err
	}

	return nil
}
