## Статический анализ и тестирование

Запуск статического анализа и тестов с детектором гонок:
```bash
go vet ./... && go test -v -race ./...
```

Просмотр покрытия кода тестами:
```bash
go test -cover ./...
```

---

## Быстрый аналог encoding/json — easyjson

Установка библиотеки и генератора:
```bash
go get github.com/mailru/easyjson
go install github.com/mailru/easyjson/...@latest
```

Генерация сериализаторов для всех структур в файле (с использованием `snake_case` для имен полей):
```bash
easyjson -all -snake_case myjson.go
```


PostgreSQL DSN пример переменной окружения:
```bash
export DATABASE_DSN='host=localhost user=user password=pwd dbname=dbname sslmode=disable'
```