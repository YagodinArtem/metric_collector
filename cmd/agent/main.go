package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/YagodinArtem/metric_collector.git/internal/agent"
	"github.com/YagodinArtem/metric_collector.git/internal/config"
	"github.com/YagodinArtem/metric_collector.git/internal/repository"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
)

func main() {

	err := runAgent()

	if err != nil {
		slog.Error("startup critical error", "error", err)
		os.Exit(1)
	}

	slog.Info("agent is stopped")

}

func runAgent() error {

	pollerCfg, senderCfg, configLoadErr := config.BuildAgentConfig()

	if pollerCfg == nil || senderCfg == nil || configLoadErr != nil {
		return fmt.Errorf("agent config loading error: %w", configLoadErr)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	storage := repository.NewMemStorage()
	mss := service.NewMemStorageMetricStorageService(storage)
	poller := agent.NewPoller(pollerCfg, mss)
	sender := agent.NewSender(senderCfg, mss)

	slog.Info("agent is running", "with poller cfg", pollerCfg, "with sender cfg", senderCfg)

	go poller.InfinityPoll()
	sender.SendWithInterval()

	return nil
}
