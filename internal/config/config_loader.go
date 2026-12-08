package config

import (
	"errors"
	"flag"
	"strconv"

	"github.com/caarlos0/env/v11"
	"go.uber.org/zap"
)

type ServerConfig struct {
	Address string `env:"ADDRESS"`
}

type PollerConfig struct {
	PollInterval int `env:"POLL_INTERVAL"`
}

type SenderConfig struct {
	Address        string `env:"ADDRESS"`
	ReportInterval int    `env:"REPORT_INTERVAL"`
}

func BuildServerConfig() (*ServerConfig, error) {

	serverAddress := flag.String("a", "localhost:8080", "server address")

	flag.Parse()

	serverCfg := &ServerConfig{
		Address: *serverAddress,
	}

	if cfgParseError := env.Parse(serverCfg); cfgParseError != nil {
		zap.S().Errorw("server env variables parsing error", "error", cfgParseError)
		return nil, cfgParseError
	}

	return serverCfg, nil
}

func BuildAgentConfig() (*PollerConfig, *SenderConfig, error) {

	agentAddress := flag.String("a", "localhost:8080", "server address")
	reportInterval := flag.String("r", "10", "report interval ")
	pollInterval := flag.String("p", "2", "poll interval ")

	flag.Parse()

	report, errReportParse := strconv.ParseInt(*reportInterval, 10, 64)
	poll, errPollParse := strconv.ParseInt(*pollInterval, 10, 64)

	if err := errors.Join(errPollParse, errReportParse); err != nil {
		return nil, nil, err
	}

	pollerCfg := &PollerConfig{
		PollInterval: int(poll),
	}

	senderCfg := &SenderConfig{
		Address:        *agentAddress,
		ReportInterval: int(report),
	}

	if cfgParseError := env.Parse(pollerCfg); cfgParseError != nil {
		zap.S().Errorw("poller env variables parsing error", "error", cfgParseError)
		return nil, nil, cfgParseError
	}

	if cfgParseError := env.Parse(senderCfg); cfgParseError != nil {
		zap.S().Errorw("sender env variables parsing error", "error", cfgParseError)
		return nil, nil, cfgParseError
	}

	return pollerCfg, senderCfg, nil

}
