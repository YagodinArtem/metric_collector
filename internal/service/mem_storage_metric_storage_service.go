package service

import (
	"errors"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
)

type MemStorageMetricStorageService struct {
	repo Repository[models.Metrics, string]
}

func NewMemStorageMetricStorageService(repo Repository[models.Metrics, string]) *MemStorageMetricStorageService {
	return &MemStorageMetricStorageService{
		repo: repo,
	}
}

func (m *MemStorageMetricStorageService) SaveNewMetric(metric *models.Metrics) (*models.Metrics, error) {
	var result *models.Metrics

	err := m.repo.WithTx(func(tx Repository[models.Metrics, string]) error {
		existMetric, err := tx.FindByID(metric.ID)
		if err != nil {
			return err
		}

		if existMetric == nil {
			_, err := tx.Save(metric)
			if err != nil {
				return err
			}
			result = metric
			return nil
		}

		if existMetric.MType != metric.MType {
			return errors.New("metric exist, but type is differ, change metric ID")
		}

		switch existMetric.MType {
		case models.Counter:
			delta := *metric.Delta + *existMetric.Delta
			existMetric.Delta = &delta
		case models.Gauge:
			existMetric.Value = metric.Value
		}

		_, err = tx.Update(existMetric)
		if err != nil {
			return err
		}

		result = existMetric
		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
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
