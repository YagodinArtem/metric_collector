package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/YagodinArtem/metric_collector.git/internal/config"
	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"go.uber.org/zap"
)

type DumpWorker interface {
	InfinityDump()
	Dump() error
	Load() error
}

type MetricsDumpWorker struct {
	mss           MetricStorageService[models.Metrics, string]
	dumpWorkerCfg *config.DumpWorkerConfig
	dumpInterval  time.Duration
}

func NewMetricsDumpWorker(
	dumpWorkerCfg *config.DumpWorkerConfig,
	mss MetricStorageService[models.Metrics, string],
) (DumpWorker, error) {
	dumpWorker := MetricsDumpWorker{
		dumpWorkerCfg: dumpWorkerCfg,
		mss:           mss,
		dumpInterval:  time.Duration(dumpWorkerCfg.DumpInterval) * time.Second,
	}

	if dumpWorker.dumpWorkerCfg.StartupRestore {
		err := dumpWorker.Load()
		if err != nil {
			zap.S().Errorw("startup dump load error", "error", err)
			return nil, err
		}
	}

	return &dumpWorker, nil
}

func (m *MetricsDumpWorker) InfinityDump() {

	if m.dumpWorkerCfg.DumpInterval == 0 {
		zap.S().Infow("dump interval is set to 0, periodic dump is disabled")
		return
	}

	for {
		time.Sleep(m.dumpInterval)
		_ = m.Dump()
	}

}

func (m *MetricsDumpWorker) Dump() error {
	if err := m.dump(); err != nil {
		zap.S().Errorw("dump failed", "error", err)
		return err
	}
	return nil
}

func (m *MetricsDumpWorker) Load() error {
	if err := m.load(); err != nil {
		zap.S().Errorw("load failed", "error", err)
		return err
	}
	return nil
}

func (m *MetricsDumpWorker) load() error {
	data, err := os.ReadFile(m.dumpWorkerCfg.DumpFilePath)

	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read dump file: %w", err)
	}

	if len(data) == 0 {
		return nil
	}

	var metrics []models.Metrics

	if err = json.Unmarshal(data, &metrics); err != nil {
		return fmt.Errorf("unmarshal metrics: %w", err)
	}

	zap.S().Infow("total metrics loaded from file", "total", len(metrics))

	var totalSaved int
	for _, metric := range metrics {

		_, metricSaveErr := m.mss.SaveNewMetric(&metric)

		if metricSaveErr != nil {
			return metricSaveErr
		}
		totalSaved++
	}

	zap.S().Infow("total metric saved to storage from file", "total", totalSaved)

	return nil
}

func (m *MetricsDumpWorker) dump() error {
	allMetricsList, err := m.mss.FindAll()
	if err != nil {
		return fmt.Errorf("get metric list: %w", err)
	}

	metricsJSON, err := json.Marshal(allMetricsList)
	if err != nil {
		return fmt.Errorf("marshal metrics: %w", err)
	}

	if err := os.WriteFile(m.dumpWorkerCfg.DumpFilePath, metricsJSON, 0644); err != nil {
		return fmt.Errorf("write dump file: %w", err)
	}

	zap.S().Infow("total data bytes dumped to file",
		"file", m.dumpWorkerCfg.DumpFilePath,
		"total bytes", len(metricsJSON),
	)
	return nil
}
