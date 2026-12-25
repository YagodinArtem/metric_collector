package service

import (
	"context"
	"errors"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"go.uber.org/zap"
)

type MetricStorage[TYPE any, ID any] interface {
	SaveMetricBatch(metric []TYPE) ([]*TYPE, error)

	SaveNewMetric(metric *TYPE) (*TYPE, error)

	Delete(metric *TYPE) (bool, error)

	FindByID(ID) (*TYPE, error)

	FindAll() ([]TYPE, error)

	SetOnSave(fn func() error)
}

type MetricStorageService struct {
	repo   Repository[models.Metrics, string]
	onSave func() error
}

func NewMetricStorageService(repo Repository[models.Metrics, string]) *MetricStorageService {
	return &MetricStorageService{
		repo: repo,
	}
}

// SaveMetricBatch TODO Test this
func (m *MetricStorageService) SaveMetricBatch(metrics []models.Metrics) ([]*models.Metrics, error) {
	idx := 0

	savedMetrics, err := m.repo.UpdateBatchAtomic(context.Background(), metrics, func(existMetric *models.Metrics) (*models.Metrics, error) {
		incoming := &metrics[idx]
		idx++
		return m.mergeMetric(existMetric, incoming)
	})
	if err != nil {
		return nil, err
	}

	if m.onSave != nil {
		if syncDumpErr := m.onSave(); syncDumpErr != nil {
			zap.S().Errorw("sync metric dump error", "error", syncDumpErr)
		}
	}

	return savedMetrics, nil
}

func (m *MetricStorageService) SaveNewMetric(incoming *models.Metrics) (*models.Metrics, error) {
	savedMetric, err := m.repo.UpdateAtomic(context.Background(), *incoming, func(existMetric *models.Metrics) (*models.Metrics, error) {
		return m.mergeMetric(existMetric, incoming)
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

func (m *MetricStorageService) mergeMetric(existMetric *models.Metrics, incoming *models.Metrics) (*models.Metrics, error) {
	if existMetric == nil {
		return incoming, nil
	}

	if existMetric.MType != incoming.MType {
		return nil, errors.New("metric exist, but type is differ, change metric ID")
	}

	switch existMetric.MType {
	case models.Counter:
		if incoming.Delta == nil {
			return nil, errors.New("counter metric delta is nil")
		}
		var currentDelta int64
		if existMetric.Delta != nil {
			currentDelta = *existMetric.Delta
		}
		delta := *incoming.Delta + currentDelta
		existMetric.Delta = &delta

	case models.Gauge:
		if incoming.Value == nil {
			return nil, errors.New("gauge metric value is nil")
		}
		val := *incoming.Value
		existMetric.Value = &val
	}

	return existMetric, nil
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
