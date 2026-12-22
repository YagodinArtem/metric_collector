package handler

import (
	"net/http"

	"github.com/YagodinArtem/metric_collector.git/internal/db"
	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"go.uber.org/zap"
)

type DBPingHandler struct {
	db db.DatabaseClient
}

func NewDBPingHandler(db db.DatabaseClient) *DBPingHandler {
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
