package db

import (
	"context"
	"database/sql"
	"time"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
)

type DatabaseClient interface {
	GetType() string
	Ping() (bool, error)
	Exec(ctx context.Context, timeout time.Duration, query string, args ...any) (sql.Result, error)
	QueryRow(ctx context.Context, timeout time.Duration, query string, args ...any) *sql.Row
	Query(ctx context.Context, timeout time.Duration, query string, args ...any) (*sql.Rows, error)
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
}

type PostgresqlClient struct {
	DBProvider *PostgresqlInitService
}

func NewDatabaseClient(db *PostgresqlInitService) DatabaseClient {
	if db == nil {
		return nil
	}
	return &PostgresqlClient{DBProvider: db}
}

func (p *PostgresqlClient) GetType() string {
	return models.PGDB
}

func (p *PostgresqlClient) Ping() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := p.DBProvider.DB.PingContext(ctx); err != nil {
		return false, err
	}
	return true, nil
}

func (p *PostgresqlClient) Exec(ctx context.Context, timeout time.Duration, query string, args ...any) (sql.Result, error) {
	qCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	return p.DBProvider.DB.ExecContext(qCtx, query, args...)
}

func (p *PostgresqlClient) QueryRow(ctx context.Context, timeout time.Duration, query string, args ...any) *sql.Row {
	qCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	return p.DBProvider.DB.QueryRowContext(qCtx, query, args...)
}

func (p *PostgresqlClient) Query(ctx context.Context, timeout time.Duration, query string, args ...any) (*sql.Rows, error) {
	qCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	return p.DBProvider.DB.QueryContext(qCtx, query, args...)
}

func (p *PostgresqlClient) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return p.DBProvider.DB.BeginTx(ctx, opts)
}
