package handler

import (
	"encoding/json"
	"html/template"
	"net/http"
	"sort"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
	"github.com/YagodinArtem/metric_collector.git/internal/util"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

var tmpl = template.Must(template.New("metrics").Parse(models.MetricsListHTMLTemplate))

type MetricHandler struct {
	mss service.MetricStorage[models.Metrics, string]
}

func NewMetricHandler(mss service.MetricStorage[models.Metrics, string]) *MetricHandler {
	return &MetricHandler{
		mss: mss,
	}
}

func (h *MetricHandler) MetricBatchJsonHandler(writer http.ResponseWriter, request *http.Request) {
	metrics, done := util.Unmarshal[[]models.Metrics](writer, request)

	if !done {
		return
	}

	updatedMetric, err := h.mss.SaveMetricBatch(metrics)

	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	writer.Header().Set(models.HeaderContentTypeKey, models.ContentTypeJSONVal)
	writer.WriteHeader(http.StatusOK)

	if err = json.NewEncoder(writer).Encode(updatedMetric); err != nil {
		zap.S().Errorw("error encoding metric response", "error", err)
	}

}

func (h *MetricHandler) MetricJSONRequestHandler(writer http.ResponseWriter, request *http.Request) {
	metric, done := util.Unmarshal[models.Metrics](writer, request)

	if !done {
		return
	}

	updatedMetric, ok := h.saveNewMetric(writer, metric)

	if !ok {
		return
	}

	writer.Header().Set(models.HeaderContentTypeKey, models.ContentTypeJSONVal)
	writer.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(writer).Encode(updatedMetric); err != nil {
		zap.S().Errorw("error encoding metric response", "error", err)
	}
}

func (h *MetricHandler) MetricRequestHandler(writer http.ResponseWriter, request *http.Request) {

	if request.Method != http.MethodPost {
		zap.S().Debug("unhandled request method", "method", request.Method)
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	metricName := chi.URLParam(request, models.MetricNameKey)

	if metricName == "" {
		zap.S().Debug("metric name not given")
		writer.WriteHeader(http.StatusNotFound)
		return
	}

	metricType := chi.URLParam(request, models.MetricTypeKey)
	metricVal := chi.URLParam(request, models.MetricValueKey)

	if !models.MetricTypeIsCorrect(metricType) {
		zap.S().Debug("metric type is incorrect", "given type", metricType)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	if !models.MetricValIsSupported(metricVal, metricType) {
		zap.S().Debug("metric val is incorrect", "given val", metricVal)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	metric := models.Metrics{
		ID:    metricName,
		MType: metricType,
		Delta: nil,
		Value: nil,
		Hash:  "",
	}

	metric.SetVal(metricVal)

	if _, ok := h.saveNewMetric(writer, metric); !ok {
		return
	}

	writer.WriteHeader(http.StatusOK)
}

func (h *MetricHandler) AllMetricsListHTML(writer http.ResponseWriter, _ *http.Request) {

	allMetrics, err := h.mss.FindAll()

	if err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		_, _ = writer.Write([]byte(http.StatusText(http.StatusInternalServerError)))
		return
	}

	sort.Slice(allMetrics, func(i, j int) bool {
		return allMetrics[i].ID < allMetrics[j].ID
	})

	jsonList := make([]string, 0, len(allMetrics))

	for _, metric := range allMetrics {

		marshal, err := json.Marshal(metric)

		if err != nil {
			zap.S().Errorw("unable to json marshall metric", "error", err)
			continue
		}

		jsonList = append(jsonList, string(marshal))

	}
	writer.Header().Set(models.HeaderContentTypeKey, models.ContentTypeTextHTMLVal)

	err = tmpl.Execute(writer, jsonList)

	if err != nil {
		zap.S().Errorw("error write html page", "error ", err)

		_, _ = writer.Write([]byte(http.StatusText(http.StatusInternalServerError)))
	}
}

func (h *MetricHandler) GetSingleMetric(writer http.ResponseWriter, request *http.Request) {

	id := chi.URLParam(request, models.MetricNameKey)

	metric, err := h.mss.FindByID(id)
	metricType := chi.URLParam(request, models.MetricTypeKey)

	if err != nil {
		zap.S().Errorw("metric find error", "error", err)
		http.Error(writer, "", http.StatusInternalServerError)
		return
	}

	if metric == nil {
		zap.S().Errorw("metric is nil error", "metric", id)
		http.NotFound(writer, request)
		return
	}

	if metric.MType != metricType {
		zap.S().Errorw("requested metric type does not match to saved", "requested metric type", metricType)
		http.NotFound(writer, request)
		return
	}

	metricVal, err := models.MetricValToStr(metric)

	if err != nil {
		zap.S().Errorw("metric val conversion error", "error", err)
		http.Error(writer, "", http.StatusInternalServerError)
		return
	}

	writer.Header().Set(models.HeaderContentTypeKey, models.ContentTypeTextPlainVal)

	_, err = writer.Write([]byte(metricVal))
	if err != nil {
		zap.S().Errorw("metric response write error", "error", err)
		http.Error(writer, "", http.StatusInternalServerError)
		return
	}

}

func (h *MetricHandler) GetSingleJSONMetric(writer http.ResponseWriter, request *http.Request) {

	metricReq, ok := util.Unmarshal[models.Metrics](writer, request)

	if !ok {
		return
	}

	metric, err := h.mss.FindByID(metricReq.ID)

	if metric == nil {
		zap.S().Errorw("metric not found ", "requested metric ID", metricReq.ID)
		http.Error(writer, "", http.StatusNotFound)
		return
	}

	if err != nil {
		zap.S().Errorw("metric find error", "error", err)
		http.Error(writer, "", http.StatusNotFound)
		return
	}

	if metric.MType != metricReq.MType {
		zap.S().Errorw(
			"requested metric type does not match to saved",
			"requested metric type",
			metricReq.MType,
			"actual type",
			metric.MType)
		http.NotFound(writer, request)
		return
	}

	metricJSON, err := json.Marshal(metric)

	if err != nil {
		zap.S().Errorw("metric marshal error", "error", err)
		http.Error(writer, "", http.StatusInternalServerError)
		return
	}

	writer.Header().Set(models.HeaderContentTypeKey, models.ContentTypeJSONVal)
	_, err = writer.Write(metricJSON)

	if err != nil {
		zap.S().Errorw("metric response body write error", "error", err)
		http.Error(writer, "", http.StatusInternalServerError)
		return
	}
}

func (h *MetricHandler) saveNewMetric(writer http.ResponseWriter, metric models.Metrics) (*models.Metrics, bool) {
	updatedMetric, err := h.mss.SaveNewMetric(&metric)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return nil, false
	}
	return updatedMetric, true
}
