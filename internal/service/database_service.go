package service

import (
	"context"
	"time"

	"github.com/YagodinArtem/metric_collector.git/internal/config/db"
)

type DatabaseService interface {
	Ping() (bool, error)
}

type PostgresqlService struct {
	db *db.PostgresqlInitService
}

func NewPostgresqlService(db *db.PostgresqlInitService) DatabaseService {
	return &PostgresqlService{db: db}
}

func (p PostgresqlService) Ping() (bool, error) {

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*1)

	defer cancel()

	err := p.db.DB.PingContext(ctx)

	if err != nil {
		return false, err
	}
	return true, nil

}
