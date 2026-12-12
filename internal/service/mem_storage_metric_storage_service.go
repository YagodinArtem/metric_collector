package service

import (
	"errors"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"go.uber.org/zap"
)

type MemStorageMetricStorageService struct {
	repo   Repository[models.Metrics, string]
	onSave func() error
}

func NewMemStorageMetricStorageService(repo Repository[models.Metrics, string]) *MemStorageMetricStorageService {
	return &MemStorageMetricStorageService{
		repo: repo,
	}
}

func (m *MemStorageMetricStorageService) SaveNewMetric(metric *models.Metrics) (*models.Metrics, error) {

	savedMetric, err := m.repo.UpdateAtomic(metric.ID, func(existMetric *models.Metrics) (*models.Metrics, error) {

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

func (m *MemStorageMetricStorageService) FindByID(id string) (*models.Metrics, error) {
	return m.repo.FindByID(id)
}

func (m *MemStorageMetricStorageService) FindAll() ([]models.Metrics, error) {
	return m.repo.FindAll()
}

func (m *MemStorageMetricStorageService) Delete(metric *models.Metrics) (bool, error) {

	savedMetric, err := m.repo.FindByID(metric.ID)

	if err != nil {
		return false, err
	}

	if savedMetric == nil {
		return false, nil
	}

	return m.repo.DeleteByID(savedMetric.ID)
}

func (m *MemStorageMetricStorageService) SetOnSave(fn func() error) {
	m.onSave = fn
}
