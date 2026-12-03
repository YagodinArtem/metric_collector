package handler

import (
	"encoding/json"
	"html/template"
	"net/http"
	"sort"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

const (
	HeaderContentTypeKey    = "Content-Type"
	ContentTypeTextPlainVal = "text/plain"
	ContentTypeTextHTMLVal  = "text/html; charset=utf-8"

	htmlTemplate = `<html>
<head>
    <title>Metrics list</title>
</head>
<body>
    <h1>Metrics list</h1>
    <div>
        {{range .}}
            <pre>{{.}}</pre>
        {{else}}
            <p>no metrics found</p>
        {{end}}
    </div>
</body>
</html>`
)

var tmpl = template.Must(template.New("metrics").Parse(htmlTemplate))

type MetricHandler struct {
	mss MetricStorageService[models.Metrics, string]
}

func NewMetricHandler(mss MetricStorageService[models.Metrics, string]) *MetricHandler {
	return &MetricHandler{
		mss: mss,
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

	updatedMetric, err := h.mss.SaveNewMetric(&metric)

	if err != nil {
		zap.S().Error("metric saving error", "error", err)
		writer.WriteHeader(http.StatusInternalServerError)
		_, _ = writer.Write([]byte(http.StatusText(http.StatusInternalServerError)))
		return
	}

	if updatedMetric != nil {
		zap.S().Debug("saved!", "metric", updatedMetric)
		writer.WriteHeader(http.StatusOK)
	} else {
		zap.S().Error("metric not saved", "metric", metric)
		writer.WriteHeader(http.StatusInternalServerError)
	}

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
			zap.S().Error("unable to json marshall metric", "error", err)
			continue
		}

		jsonList = append(jsonList, string(marshal))

	}
	writer.Header().Set(HeaderContentTypeKey, ContentTypeTextHTMLVal)

	err = tmpl.Execute(writer, jsonList)

	if err != nil {
		zap.S().Error("error write html page", "error ", err)

		_, _ = writer.Write([]byte(http.StatusText(http.StatusInternalServerError)))
	}
}

func (h *MetricHandler) GetSingleMetric(writer http.ResponseWriter, request *http.Request) {

	id := chi.URLParam(request, models.MetricNameKey)

	metric, err := h.mss.FindByID(id)

	if err != nil {
		zap.S().Error("metric find error", "error", err)
		http.Error(writer, "", http.StatusInternalServerError)
		return
	}

	if metric == nil {
		zap.S().Error("metric is nil error", "metric", id)
		http.NotFound(writer, request)
		return
	}

	metricType := chi.URLParam(request, models.MetricTypeKey)

	if metric.MType != metricType {
		zap.S().Error("requested metric type does not match to saved", "requested metric type", metricType)
		http.NotFound(writer, request)
		return
	}

	metricVal, err := models.MetricValToStr(metric)

	if err != nil {
		zap.S().Error("metric val conversion error", "error", err)
		http.Error(writer, "", http.StatusInternalServerError)
		return
	}

	writer.Header().Set(HeaderContentTypeKey, ContentTypeTextPlainVal)
	_, _ = writer.Write([]byte(metricVal))

}
