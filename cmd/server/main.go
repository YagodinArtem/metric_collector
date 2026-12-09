package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/YagodinArtem/metric_collector.git/internal"
	"github.com/YagodinArtem/metric_collector.git/internal/config"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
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
	loggerCfg.Encoding = "console"
	loggerCfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	loggerCfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	loggerCfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)

	logger, err := loggerCfg.Build()

	if err != nil {
		return err
	}

	zap.ReplaceGlobals(logger)

	serverCfg, dumpWorkerCfg, configLoadErr := config.LoadConfigs()

	if configLoadErr != nil {
		return fmt.Errorf("server config loading error: %w", configLoadErr)
	}

	storageService := internal.BuildMemStorageService()

	router, err := internal.BuildRouter(storageService)
	if err != nil {
		zap.S().Fatal("unable to build router, fatal", "error", err)
	}

	dumpWorker, err := service.NewMetricsDumpWorker(dumpWorkerCfg, storageService)
	if err != nil {
		zap.S().Errorw("dump worker startup error", "error", err)
		return err
	}

	if dumpWorkerCfg.DumpInterval == 0 {
		storageService.SetOnSave(dumpWorker.Dump)
	}

	go dumpWorker.InfinityDump()

	zap.S().Infow("server is running on ", "server cfg", serverCfg, "dump worker cfg", dumpWorkerCfg)
	err = http.ListenAndServe(serverCfg.Address, router)

	if err != nil {
		zap.S().Errorw("error caught when running server", "error", err)
		return err
	}

	return nil
}
