package middleware

import (
	"net/http"
	"time"

	"go.uber.org/zap"
)

type responseInfo struct {
	status int
	size   int
}

type responseWriterLogger struct {
	http.ResponseWriter
	responseInfo *responseInfo
}

func (r *responseWriterLogger) Write(b []byte) (int, error) {
	write, err := r.ResponseWriter.Write(b)
	r.responseInfo.size += write
	return 0, err
}

func (r *responseWriterLogger) WriteHeader(statusCode int) {
	r.ResponseWriter.WriteHeader(statusCode)
	r.responseInfo.status = statusCode
}

func WithLog(handlerFunc http.Handler) http.Handler {

	logFn := func(writer http.ResponseWriter, request *http.Request) {
		requestStart := time.Now()

		uri := request.RequestURI
		method := request.Method

		ri := &responseInfo{
			status: http.StatusOK,
			size:   0,
		}

		rwl := &responseWriterLogger{
			writer,
			ri,
		}

		handlerFunc.ServeHTTP(rwl, request)

		elapsedTime := time.Since(requestStart)

		zap.S().Infow(
			"request info",
			"uri", uri,
			"method", method,
			"elapsed time ms", elapsedTime,
			"response status", rwl.responseInfo.status,
			"response body size", rwl.responseInfo.size,
		)

	}

	return http.HandlerFunc(logFn)

}
