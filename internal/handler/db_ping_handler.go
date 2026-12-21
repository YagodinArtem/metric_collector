package handler

import (
	"net/http"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
	"go.uber.org/zap"
)

type DBPingHandler struct {
	db service.DatabaseService
}

func NewDBPingHandler(db service.DatabaseService) *DBPingHandler {
	return &DBPingHandler{db: db}
}

func (h DBPingHandler) Ping(writer http.ResponseWriter, _ *http.Request) {
	ping, err := h.db.Ping()

	if err != nil || !ping {
		zap.S().Errorw("DB ping error", "error", err, "ping", ping)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	writer.Header().Set(models.HeaderContentTypeKey, models.ContentTypeTextPlainVal)
	writer.WriteHeader(http.StatusOK)

}
