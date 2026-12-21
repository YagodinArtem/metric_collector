package config

import (
	"errors"
	"flag"
	"os"
	"strconv"

	"github.com/caarlos0/env/v11"
	"go.uber.org/zap"
)

type ServerConfig struct {
	Address string `env:"ADDRESS"`
}

type DumpWorkerConfig struct {
	DumpInterval   int    `env:"STORE_INTERVAL"`
	DumpFilePath   string `env:"FILE_STORAGE_PATH"`
	StartupRestore bool   `env:"RESTORE"`
}

type PollerConfig struct {
	PollInterval int `env:"POLL_INTERVAL"`
}

type SenderConfig struct {
	Address        string `env:"ADDRESS"`
	ReportInterval int    `env:"REPORT_INTERVAL"`
}

type DBConfig struct {
	DBDSN string `env:"DATABASE_DSN"`
}

func LoadConfigs() (*ServerConfig, *DumpWorkerConfig, *DBConfig, error) {

	defaultMetricDumpFilePathString := os.Getenv("HOME") + "/metrics/dump.json"

	serverAddress := flag.String("a", "localhost:8080", "server address")
	metricStoreInterval := flag.Int("i", 300, "interval server to store metrics into a file")
	defaultMetricDumpFilePath := flag.String("f", defaultMetricDumpFilePathString, "default file path to dump metrics")
	startupRestore := flag.Bool("r", false, "tells server to load metrics from startup")
	dbDSN := flag.String("d", "-", "database DSN")

	flag.Parse()

	serverCfg := &ServerConfig{
		Address: *serverAddress,
	}

	dumpWorkerCfg := &DumpWorkerConfig{
		DumpInterval:   *metricStoreInterval,
		DumpFilePath:   *defaultMetricDumpFilePath,
		StartupRestore: *startupRestore,
	}

	dbCfg := &DBConfig{
		DBDSN: *dbDSN,
	}

	if dbCfgErr := env.Parse(dbCfg); dbCfgErr != nil {
		zap.S().Errorw("db env variables parsing error", "error", dbCfgErr)
		return nil, nil, nil, dbCfgErr
	}

	if serverCfgParseError := env.Parse(serverCfg); serverCfgParseError != nil {
		zap.S().Errorw("server env variables parsing error", "error", serverCfgParseError)
		return nil, nil, nil, serverCfgParseError
	}

	if dumpWorkerCfgParseError := env.Parse(dumpWorkerCfg); dumpWorkerCfgParseError != nil {
		zap.S().Errorw("dump worker variables parsing error", "error", dumpWorkerCfgParseError)
		return nil, nil, nil, dumpWorkerCfgParseError
	}

	return serverCfg, dumpWorkerCfg, dbCfg, nil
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
