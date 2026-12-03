package agent

import (
	"fmt"
	"net/http"
	"time"

	"github.com/YagodinArtem/metric_collector.git/internal/config"
	"github.com/YagodinArtem/metric_collector.git/internal/handler"
	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"go.uber.org/zap"
)

const metricUpdateURLTemplate = "http://%s/update/%s/%s/%s"

type Sender interface {
	SendWithInterval()
}

type DefaultSender struct {
	interval time.Duration
	address  string
	mss      handler.MetricStorageService[models.Metrics, string]
	client   http.Client
}

func NewSender(
	cfg *config.SenderConfig,
	mss handler.MetricStorageService[models.Metrics, string]) Sender {

	client := http.Client{
		Timeout: time.Second * 5,
	}

	return &DefaultSender{
		interval: time.Duration(cfg.ReportInterval) * time.Second,
		address:  cfg.Address,
		mss:      mss,
		client:   client,
	}
}

func (d DefaultSender) SendWithInterval() {

	for {
		time.Sleep(d.interval)
		d.send()
	}

}

func (d DefaultSender) send() {
	metrics, _ := d.mss.FindAll()

	for _, m := range metrics {

		valStr, err := models.MetricValToStr(&m)

		if err != nil {
			zap.S().Error("metric val is nil", "metric", m)
			continue
		}

		url := fmt.Sprintf(metricUpdateURLTemplate, d.address, m.MType, m.ID, valStr)

		post, err := d.client.Post(url, handler.ContentTypeTextPlainVal, nil)

		if err != nil {
			zap.S().Error("metric POST error", "error", err)
		} else {
			zap.S().Infow("metric POST result", "metric", m, "response code", post.StatusCode)
			_ = post.Body.Close()
			d.postHandle(&m)
		}

	}

}

func (d DefaultSender) postHandle(m *models.Metrics) {

	switch m.ID {
	case "PollCount":
		_, _ = d.mss.Delete(m)
	}
}
