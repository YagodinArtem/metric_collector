package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/YagodinArtem/metric_collector.git/migrations"
	_ "github.com/YagodinArtem/metric_collector.git/migrations"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"go.uber.org/zap"
)

func RunMigrations(sqlDB *sql.DB) error {
	sourceDriver, err := iofs.New(migrations.Migrations, ".")

	if err != nil || sourceDriver == nil {
		return fmt.Errorf("iofs new: %w", err)
	}

	defer func() {
		if err := sourceDriver.Close(); err != nil {
			zap.S().Warnw("close migration source", "error", err)
		}
	}()

	dbDriver, err := postgres.WithInstance(sqlDB, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("postgres with instance: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", sourceDriver, "postgres", dbDriver)

	if err != nil || m == nil {
		return fmt.Errorf("migrate new with instance: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}

	version, dirty, err := m.Version()

	if err != nil {
		return fmt.Errorf("migration version: %w", err)
	}

	zap.S().Infow("migrations successful", "version", version, "dirty", dirty)

	return nil
}
