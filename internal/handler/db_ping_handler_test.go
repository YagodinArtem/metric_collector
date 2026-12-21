package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDBPingHandler_Ping(t *testing.T) {
	handler := NewDBPingHandler(postgresqlService)

	request := httptest.NewRequest(http.MethodGet, "/ping", nil)
	writer := httptest.NewRecorder()

	handler.Ping(writer, request)

	require.Equal(t, http.StatusOK, writer.Code)
}
