package models

const (
	MetricTypeKey                = "type"
	MetricNameKey                = "name"
	MetricValueKey               = "value"
	HeaderContentTypeKey         = "Content-Type"
	HeaderContentEncodingKey     = "Content-Encoding"
	HeaderAcceptEncodingKey      = "Accept-Encoding"
	HeaderContentEncodingValGZIP = "gzip"
	ContentTypeTextPlainVal      = "text/plain"
	ContentTypeJSONVal           = "application/json"
	ContentTypeTextHTMLVal       = "text/html; charset=utf-8"

	PGDB = "pg"

	MetricsListHTMLTemplate = `<html>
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
