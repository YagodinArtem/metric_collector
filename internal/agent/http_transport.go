package agent

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"go.uber.org/zap"
)

var GZIPList = []string{models.ContentTypeJSONVal, models.ContentTypeTextPlainVal}

type HTTPTransport interface {
	DoRequest(method, url, contentType string, body io.Reader) (resp *http.Response, err error)
	Post(url, contentType string, body io.Reader) (resp *http.Response, err error)
	Get(url string) (resp *http.Response, err error)
}

type GZIPHTTPTransport struct {
	client http.Client
}

func NewGZIPHTTPTransport(requestTimeout int) *GZIPHTTPTransport {

	return &GZIPHTTPTransport{
		client: http.Client{Timeout: time.Second * time.Duration(requestTimeout)},
	}
}

func (g *GZIPHTTPTransport) DoRequest(method, url, contentType string, body io.Reader) (resp *http.Response, err error) {

	switch method {
	case http.MethodPost:
		return g.post(url, contentType, body)
	case http.MethodGet:
		return g.get(url)
	default:
		return nil, errors.New("unsupported request method")
	}
}

func (g *GZIPHTTPTransport) Post(url, contentType string, body io.Reader) (resp *http.Response, err error) {
	return g.DoRequest(http.MethodPost, url, contentType, body)
}

func (g *GZIPHTTPTransport) Get(url string) (resp *http.Response, err error) {
	return g.DoRequest(http.MethodGet, url, "", nil)
}

func (g *GZIPHTTPTransport) post(url, contentType string, body io.Reader) (resp *http.Response, err error) {

	if !slices.Contains(GZIPList, contentType) || body == nil {
		return g.client.Post(url, contentType, body)
	}

	rawBytes, err := io.ReadAll(body)

	if err != nil {
		return nil, err
	}

	buf := bytes.NewBuffer(nil)

	gzWriter := gzip.NewWriter(buf)

	_, err = gzWriter.Write(rawBytes)

	if err != nil {
		return nil, err
	}

	err = gzWriter.Close()

	if err != nil {
		return nil, err
	}

	rawSize := len(rawBytes)
	compressedSize := buf.Len()

	request, err := http.NewRequest(http.MethodPost, url, buf)

	if err != nil {
		return nil, err
	}

	request.Header.Set(models.HeaderContentEncodingKey, models.HeaderContentEncodingValGZIP)
	request.Header.Set(models.HeaderContentTypeKey, contentType)

	zap.S().Infow("request compression info", "url", url, "raw bytes len", rawSize, "compressed len", compressedSize)

	do, err := g.client.Do(request)

	if err != nil {
		return nil, err
	}

	return do, nil

}

func (g *GZIPHTTPTransport) get(url string) (resp *http.Response, err error) {
	return g.client.Get(url)
}
