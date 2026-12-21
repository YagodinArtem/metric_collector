package handler

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/YagodinArtem/metric_collector.git/internal/config"
	"github.com/YagodinArtem/metric_collector.git/internal/config/db"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var dbConfig *config.DBConfig
var pgInitService *db.PostgresqlInitService
var postgresqlService service.DatabaseService

func TestMain(m *testing.M) {
	ctx := context.Background()

	user := "metricsadmin"
	pwd := "123456"
	dbName := "metricsdb"

	pgContainer, err := postgres.Run(ctx,
		"postgres:18",
		postgres.WithDatabase(dbName),
		postgres.WithUsername(user),
		postgres.WithPassword(pwd),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(15*time.Second),
		),
	)
	if err != nil || pgContainer == nil {
		log.Fatalf("failed to start postgres container: %v", err)
	}

	host, err := pgContainer.Host(ctx)
	if err != nil {
		log.Fatalf("failed to get container host: %v", err)
	}
	port, err := pgContainer.MappedPort(ctx, "5432/tcp")
	if err != nil {
		log.Fatalf("failed to get mapped port: %v", err)
	}

	testPgDSN := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port.Port(), user, pwd, dbName,
	)

	dbConfig = &config.DBConfig{DBDSN: testPgDSN}

	pgInitService = db.NewPostgresqlInitService(dbConfig)
	postgresqlService = service.NewPostgresqlService(pgInitService)

	code := m.Run()

	if err := testcontainers.TerminateContainer(pgContainer); err != nil {
		log.Printf("failed to terminate container: %v", err)
	}

	os.Exit(code)
}
