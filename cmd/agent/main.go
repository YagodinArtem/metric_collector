package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/YagodinArtem/metric_collector.git/internal/agent"
	"github.com/YagodinArtem/metric_collector.git/internal/config"
	"github.com/YagodinArtem/metric_collector.git/internal/repository"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	err := runAgent()
	if err != nil {
		slog.Error("startup critical error", "error", err)
		os.Exit(1)
	}
}

func runAgent() error {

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

	pollerCfg, senderCfg, configLoadErr := config.BuildAgentConfig()

	if pollerCfg == nil || senderCfg == nil || configLoadErr != nil {
		return fmt.Errorf("agent config loading error: %w", configLoadErr)
	}

	storage := repository.NewMemStorage()
	mss := service.NewMemStorageMetricStorageService(storage)
	poller := agent.NewPoller(pollerCfg, mss)
	sender := agent.NewSender(senderCfg, mss)

	zap.S().Info("agent is running", "with poller cfg", pollerCfg, "with sender cfg", senderCfg)

	go poller.InfinityPoll()
	sender.SendWithInterval()

	return nil
}
