package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/YagodinArtem/metric_collector.git/internal"
	"github.com/YagodinArtem/metric_collector.git/internal/config"
	dbclient "github.com/YagodinArtem/metric_collector.git/internal/db"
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

	serverCfg, dumpWorkerCfg, dbCfg, configLoadErr := config.LoadConfigs()

	if configLoadErr != nil {
		return fmt.Errorf("server config loading error: %w", configLoadErr)
	}

	if dbCfg == nil {
		zap.S().Fatal("unable to load DB cfg", "error", err)
	}

	var dbClient dbclient.DatabaseClient
	if dbCfg.DBDSN != "" {

		var pgDB *dbclient.PostgresqlInitService
		if dbCfg.DBDSN != "" {
			pgDB = dbclient.NewPostgresqlInitService(dbCfg)
			defer func(pgDB *dbclient.PostgresqlInitService) {
				if err := pgDB.Close(); err != nil {
					zap.S().Errorw("error closing DB connect", "error", err)
				}
			}(pgDB)
		}

		if pgDB != nil {
			zap.S().Infow("db cfg is not nil, starting DB service")

			err = dbclient.RunMigrations(pgDB.DB)

			if err != nil {
				zap.S().Fatalw("up migrations error", "error", err)
			}

			dbClient = dbclient.NewDatabaseClient(pgDB)
		}
	}

	storageService := internal.BuildStorageService(dbClient)
	router, err := internal.BuildRouter(storageService)

	if err != nil {
		zap.S().Fatal("unable to build router fatal", "error", err)
	}

	internal.AppendPingToRouter(dbClient, router)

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
