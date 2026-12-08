package internal

import (
	"github.com/YagodinArtem/metric_collector.git/internal/handler"
	"github.com/YagodinArtem/metric_collector.git/internal/middleware"
	"github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/YagodinArtem/metric_collector.git/internal/repository"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
	"github.com/go-chi/chi/v5"
)

func BuildMemStorageService() handler.MetricStorageService[models.Metrics, string] {
	return service.NewMemStorageMetricStorageService(BuildMemStorage())
}

func BuildMemStorage() *repository.MemStorage {
	return repository.NewMemStorage()
}

func BuildRouter(mss handler.MetricStorageService[models.Metrics, string]) (chi.Router, error) {
	router := chi.NewRouter()

	router.Use(middleware.WithLog)

	postMetricJSONPattern := "/update"
	postMetricValuePattern := "/value"
	postMetricPattern := "/update/{type}/{name}/{value}"
	getMetricPattern := "/value/{type}/{name}"
	defaultPath := "/"

	metricHandler := handler.NewMetricHandler(mss)

	router.Post(postMetricPattern, metricHandler.MetricRequestHandler)
	router.Post(postMetricJSONPattern, metricHandler.MetricJSONRequestHandler)
	router.Post(postMetricValuePattern, metricHandler.GetSingleJSONMetric)
	router.Get(getMetricPattern, metricHandler.GetSingleMetric)
	router.Get(defaultPath, metricHandler.AllMetricsListHTML)

	return router, nil
}
