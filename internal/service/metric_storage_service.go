package service

import models "github.com/YagodinArtem/metric_collector.git/internal/model"

type MetricStorageService[TYPE any, ID any] interface {
	SaveNewMetric(metric *TYPE) (*models.Metrics, error)

	Delete(metric *TYPE) (bool, error)

	FindByID(ID) (*TYPE, error)

	FindAll() ([]TYPE, error)

	SetOnSave(fn func() error)
}
