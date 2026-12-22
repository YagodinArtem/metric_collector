package db

import (
	"context"
	"database/sql"
	"time"

	"github.com/YagodinArtem/metric_collector.git/internal/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
)

type PostgresqlInitService struct {
	DB *sql.DB
}

func NewPostgresqlInitService(dbCfg *config.DBConfig) *PostgresqlInitService {
	db, err := open(dbCfg)

	if err != nil || db == nil {
		zap.S().Errorw("open DB connect error", "error", err)
		return nil
	}

	return &PostgresqlInitService{
		DB: db,
	}

}

func (p *PostgresqlInitService) Close() error {
	if p.DB != nil {
		return p.DB.Close()
	}
	return nil
}

func open(dbCfg *config.DBConfig) (*sql.DB, error) {

	db, err := sql.Open("pgx", dbCfg.DBDSN)

	if err != nil {
		zap.S().Errorw("DB connect open error", "error", err)
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	if err = db.PingContext(ctx); err != nil {
		zap.S().Errorw("unable to ping DB", "error", err)
		_ = db.Close()
		return nil, err
	}

	return db, nil
}
