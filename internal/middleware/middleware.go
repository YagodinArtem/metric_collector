package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"time"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/timewasted/go-accept-headers"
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
	return write, err
}

func (r *responseWriterLogger) WriteHeader(statusCode int) {
	r.ResponseWriter.WriteHeader(statusCode)
	r.responseInfo.status = statusCode
}

func WithLog(next http.Handler) http.Handler {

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

		next.ServeHTTP(rwl, request)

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

func UNGZIP(next http.Handler) http.Handler {

	ungzipFn := func(writer http.ResponseWriter, request *http.Request) {

		if !hasGzipEncoding(request.Header) {
			next.ServeHTTP(writer, request)
			return
		}

		gzReader, err := gzip.NewReader(request.Body)

		if err != nil {
			writer.WriteHeader(http.StatusBadRequest)
			return
		}

		defer func(gzReader *gzip.Reader) {
			_ = gzReader.Close()
		}(gzReader)

		request.Body = gzReader
		next.ServeHTTP(writer, request)
	}

	return http.HandlerFunc(ungzipFn)
}

type gzipWriter struct {
	http.ResponseWriter
	Writer io.Writer
}

func (w gzipWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

func GZIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {

		acceptEncoding := request.Header.Get(models.HeaderAcceptEncodingKey)

		if acceptEncoding == "" {
			next.ServeHTTP(writer, request)
			return
		}

		negotiated, err := accept.Negotiate(acceptEncoding, models.HeaderContentEncodingValGZIP)

		if err != nil {
			zap.S().Warnw("error parse header values", "error", err)
			next.ServeHTTP(writer, request)
			return
		}

		if negotiated != models.HeaderContentEncodingValGZIP {
			next.ServeHTTP(writer, request)
			return
		}

		gz, err := gzip.NewWriterLevel(writer, gzip.BestSpeed)
		if err != nil {
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer func(gz *gzip.Writer) {
			_ = gz.Close()
		}(gz)

		writer.Header().Set(models.HeaderContentEncodingKey, models.HeaderContentEncodingValGZIP)
		next.ServeHTTP(gzipWriter{ResponseWriter: writer, Writer: gz}, request)
	})
}

func hasGzipEncoding(headers http.Header) bool {
	for _, val := range headers.Values(models.HeaderContentEncodingKey) {
		for part := range strings.SplitSeq(val, ",") {
			if strings.EqualFold(strings.TrimSpace(part), models.HeaderContentEncodingValGZIP) {
				return true
			}
		}
	}
	return false
}
