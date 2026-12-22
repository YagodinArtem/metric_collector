package service

import (
	"context"
	"errors"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"go.uber.org/zap"
)

type MetricStorageService struct {
	repo   Repository[models.Metrics, string]
	onSave func() error
}

func NewMetricStorageService(repo Repository[models.Metrics, string]) *MetricStorageService {
	return &MetricStorageService{
		repo: repo,
	}
}

func (m *MetricStorageService) SaveNewMetric(metric *models.Metrics) (*models.Metrics, error) {

	savedMetric, err := m.repo.UpdateAtomic(context.Background(), metric.ID, func(existMetric *models.Metrics) (*models.Metrics, error) {

		if existMetric == nil {
			return metric, nil
		}

		if existMetric.MType != metric.MType {
			return nil, errors.New("metric exist, but type is differ, change metric ID")
		}

		switch existMetric.MType {
		case models.Counter:
			if metric.Delta == nil {
				return nil, errors.New("counter metric delta is nil")
			}
			var currentDelta int64
			if existMetric.Delta != nil {
				currentDelta = *existMetric.Delta
			}
			delta := *metric.Delta + currentDelta
			existMetric.Delta = &delta

		case models.Gauge:
			if metric.Value == nil {
				return nil, errors.New("gauge metric value is nil")
			}
			val := *metric.Value
			existMetric.Value = &val
		}

		return existMetric, nil
	})

	if err == nil && savedMetric != nil {

		if m.onSave != nil {
			if syncDumpErr := m.onSave(); syncDumpErr != nil {
				zap.S().Errorw("sync metric dump error", "error", syncDumpErr)
			}
		}
	}

	return savedMetric, err
}

func (m *MetricStorageService) FindByID(id string) (*models.Metrics, error) {
	return m.repo.FindByID(context.Background(), id)
}

func (m *MetricStorageService) FindAll() ([]models.Metrics, error) {
	return m.repo.FindAll(context.Background())
}

func (m *MetricStorageService) Delete(metric *models.Metrics) (bool, error) {

	savedMetric, err := m.repo.FindByID(context.Background(), metric.ID)

	if err != nil {
		return false, err
	}

	if savedMetric == nil {
		return false, nil
	}

	return m.repo.DeleteByID(context.Background(), savedMetric.ID)
}

func (m *MetricStorageService) SetOnSave(fn func() error) {
	m.onSave = fn
}
