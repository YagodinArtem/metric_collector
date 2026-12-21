package internal

import (
	"github.com/YagodinArtem/metric_collector.git/internal/handler"
	"github.com/YagodinArtem/metric_collector.git/internal/middleware"
	"github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/YagodinArtem/metric_collector.git/internal/repository"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
	"github.com/go-chi/chi/v5"
	middleware2 "github.com/go-chi/chi/v5/middleware"
)

func BuildMemStorageService() service.MetricStorageService[models.Metrics, string] {
	return service.NewMemStorageMetricStorageService(BuildMemStorage())
}

func BuildMemStorage() *repository.MemStorage {
	return repository.NewMemStorage()
}

func BuildRouter(
	mss service.MetricStorageService[models.Metrics, string],
) (*chi.Mux, error) {
	router := chi.NewRouter()

	router.Use(middleware.WithLog)
	router.Use(middleware.UNGZIP)
	router.Use(middleware2.StripSlashes)
	router.Use(middleware.GZIP)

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

func AppendPingToRouter(
	db service.DatabaseService,
	router *chi.Mux) {

	dbPing := "/ping"
	pingHandler := handler.NewDBPingHandler(db)
	router.Get(dbPing, pingHandler.Ping)
}
