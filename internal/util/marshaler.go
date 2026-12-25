package util

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"
)

func Unmarshal[EXPECTED any](writer http.ResponseWriter, request *http.Request) (EXPECTED, bool) {
	var res EXPECTED

	err := json.NewDecoder(request.Body).Decode(&res)
	if err != nil {
		zap.S().Errorw("error unmarshal request body", "error", err)
		writer.WriteHeader(http.StatusBadRequest)
		return res, false
	}

	return res, true
}
