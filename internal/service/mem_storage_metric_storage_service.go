package service

import (
	"errors"
	"sync"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
)

type MemStorageMetricStorageService struct {
	repo Repository[models.Metrics, string]
	lock sync.RWMutex
}

func NewMemStorageMetricStorageService(repo Repository[models.Metrics, string]) *MemStorageMetricStorageService {
	return &MemStorageMetricStorageService{
		repo: repo,
	}
}

func (m *MemStorageMetricStorageService) SaveNewMetric(metric *models.Metrics) (*models.Metrics, error) {

	m.lock.Lock()
	defer m.lock.Unlock()

	existMetric, err := m.repo.FindByID(metric.ID)

	if err != nil {
		return nil, err
	}

	if existMetric == nil {
		_, err := m.repo.Save(metric)

		if err != nil {
			return nil, err
		}
		return metric, err
	}

	if existMetric.MType != metric.MType {
		return nil, errors.New("metric exist, but type is differ, change metric ID")
	}

	switch existMetric.MType {
	case models.Counter:

		delta := *metric.Delta + *existMetric.Delta
		existMetric.Delta = &delta

	case models.Gauge:
		existMetric.Value = metric.Value
	}

	_, err = m.repo.Update(existMetric)

	if err != nil {
		return nil, err
	}

	return existMetric, nil

}

func (m *MemStorageMetricStorageService) FindByID(id string) (*models.Metrics, error) {
	return m.repo.FindByID(id)
}

func (m *MemStorageMetricStorageService) FindAll() ([]models.Metrics, error) {
	return m.repo.FindAll()
}

func (m *MemStorageMetricStorageService) Delete(metric *models.Metrics) (bool, error) {

	savedMetric, _ := m.repo.FindByID(metric.ID)

	if savedMetric == nil {
		return false, nil
	}

	return m.repo.DeleteByID(savedMetric.ID)
}
