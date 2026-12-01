package config

import (
	"errors"
	"flag"
	"fmt"
	"strconv"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type ServerConfig struct {
	Address string `env:"SERVER_ADDRESS" envDefault:"localhost:8080"`
}

type PollerConfig struct {
	PollInterval int `env:"POLL_INTERVAL" envDefault:"2"`
}

type SenderConfig struct {
	Address        string `env:"SERVER_ADDRESS" envDefault:"localhost:8080"`
	ReportInterval int    `env:"REPORT_INTERVAL" envDefault:"10"`
}

func LoadServerConfig() (*ServerConfig, error) {

	_ = godotenv.Load(".env.local")

	var cfg ServerConfig
	err := env.Parse(&cfg)

	if err != nil {
		return nil, fmt.Errorf("server config loading error: %w", err)
	}

	return &cfg, nil
}

func ServerFlagConfig() (*ServerConfig, error) {

	serverAddress := flag.String("a", "localhost:8080", "server address")

	flag.Parse()

	return &ServerConfig{
		Address: *serverAddress,
	}, nil
}

func LoadAgentConfig() (*PollerConfig, error) {

	_ = godotenv.Load(".env.local")

	var cfg PollerConfig
	err := env.Parse(&cfg)

	if err != nil {
		return nil, fmt.Errorf("agent config loading error: %w", err)
	}

	return &cfg, nil
}

func AgentFlagConfig() (*PollerConfig, *SenderConfig, error) {

	agentAddress := flag.String("a", "localhost:8080", "server address")
	reportInterval := flag.String("r", "10", "report interval ")
	pollInterval := flag.String("p", "2", "poll interval ")

	flag.Parse()

	report, errReportParse := strconv.ParseInt(*reportInterval, 10, 64)
	poll, errPollParse := strconv.ParseInt(*pollInterval, 10, 64)

	if err := errors.Join(errPollParse, errReportParse); err != nil {
		return nil, nil, err
	}

	return &PollerConfig{
		PollInterval: int(poll),
	}, &SenderConfig{
		Address:        *agentAddress,
		ReportInterval: int(report),
	}, nil

}
