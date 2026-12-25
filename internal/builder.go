package internal

import (
	"github.com/YagodinArtem/metric_collector.git/internal/db"
	"github.com/YagodinArtem/metric_collector.git/internal/handler"
	"github.com/YagodinArtem/metric_collector.git/internal/middleware"
	"github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/YagodinArtem/metric_collector.git/internal/repository"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
	"github.com/go-chi/chi/v5"
	middleware2 "github.com/go-chi/chi/v5/middleware"
)

func BuildStorageService(dbClient db.DatabaseClient) service.MetricStorage[models.Metrics, string] {

	if dbClient == nil {
		return service.NewMetricStorageService(BuildMemStorage())
	}

	switch dbClient.GetType() {
	case models.PGDB:
		{
			return service.NewMetricStorageService(BuildPGStorage(dbClient))
		}
	default:
		return service.NewMetricStorageService(BuildMemStorage())
	}
}

func BuildMemStorage() service.Repository[models.Metrics, string] {
	return repository.NewMemStorage()
}

func BuildPGStorage(dbClient db.DatabaseClient) service.Repository[models.Metrics, string] {
	return repository.NewPGMetricStorage(dbClient)
}

func BuildRouter(
	mss service.MetricStorage[models.Metrics, string],
) (*chi.Mux, error) {
	router := chi.NewRouter()

	router.Use(middleware.WithLog)
	router.Use(middleware.UNGZIP)
	router.Use(middleware2.StripSlashes)
	router.Use(middleware.GZIP)

	postMetricJSONPattern := "/update"
	postMetricsBatchJSONPattern := "/updates"
	postMetricValuePattern := "/value"
	postMetricPattern := "/update/{type}/{name}/{value}"
	getMetricPattern := "/value/{type}/{name}"
	defaultPath := "/"

	metricHandler := handler.NewMetricHandler(mss)

	router.Post(postMetricPattern, metricHandler.MetricRequestHandler)
	router.Post(postMetricJSONPattern, metricHandler.MetricJSONRequestHandler)
	router.Post(postMetricsBatchJSONPattern, metricHandler.MetricJSONRequestHandler)
	router.Post(postMetricValuePattern, metricHandler.GetSingleJSONMetric)
	router.Get(getMetricPattern, metricHandler.GetSingleMetric)
	router.Get(defaultPath, metricHandler.AllMetricsListHTML)

	return router, nil
}

func AppendPingToRouter(
	db db.DatabaseClient,
	router *chi.Mux) {

	dbPing := "/ping"
	pingHandler := handler.NewDBPingHandler(db)
	router.Get(dbPing, pingHandler.Ping)
}
