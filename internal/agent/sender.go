package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/YagodinArtem/metric_collector.git/internal/config"
	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
	"go.uber.org/zap"
)

const metricUpdateURLTemplate = "http://%s/update/%s/%s/%s"
const metricUpdateViaJSONTemplate = "http://%s/update"

type Sender interface {
	SendWithInterval()
}

type DefaultMetricSender struct {
	interval  time.Duration
	address   string
	mss       service.MetricStorageService[models.Metrics, string]
	transport HTTPTransport
	sendFunc  SendMetricFunc
}

func NewSender(
	transport HTTPTransport,
	cfg *config.SenderConfig,
	mss service.MetricStorageService[models.Metrics, string],
	sendFunc SendMetricFunc,
) Sender {
	return &DefaultMetricSender{
		interval:  time.Duration(cfg.ReportInterval) * time.Second,
		address:   cfg.Address,
		mss:       mss,
		transport: transport,
		sendFunc:  sendFunc,
	}
}

func (d DefaultMetricSender) SendWithInterval() {

	for {
		time.Sleep(d.interval)
		d.send()
	}

}

func (d DefaultMetricSender) send() {
	metrics, _ := d.mss.FindAll()

	for _, m := range metrics {

		response, err := d.sendFunc(d.transport, d.address, m)

		if err != nil {
			zap.S().Errorw("metric POST error", "error", err)
		} else {
			zap.S().Infow("metric POST result", "metric", m, "response code", response.StatusCode)
			_ = response.Body.Close()
			d.postHandle(&m)
		}

	}

}

func (d DefaultMetricSender) postHandle(m *models.Metrics) {

	switch m.ID {
	case "PollCount":
		_, _ = d.mss.Delete(m)
	}
}

type SendMetricFunc func(client HTTPTransport, address string, m models.Metrics) (*http.Response, error)

func SendMetricViaURL(client HTTPTransport, address string, m models.Metrics) (*http.Response, error) {
	valStr, err := models.MetricValToStr(&m)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf(metricUpdateURLTemplate, address, m.MType, m.ID, valStr)
	return client.Post(url, models.ContentTypeTextPlainVal, nil)
}

func SendMetricViaJSON(client HTTPTransport, address string, m models.Metrics) (*http.Response, error) {
	body, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf(metricUpdateViaJSONTemplate, address)
	return client.Post(url, models.ContentTypeJSONVal, bytes.NewBuffer(body))
}
