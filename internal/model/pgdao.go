package models

import (
	"database/sql"
	"time"
)

type MetricDAO struct {
	ID         string          `db:"id"`
	Created    time.Time       `db:"created"`
	Updated    sql.NullTime    `db:"updated"`
	MetricType string          `db:"metric_type"`
	Delta      sql.NullInt64   `db:"delta"`
	Value      sql.NullFloat64 `db:"value"`
	Hash       sql.NullString  `db:"hash"`
}

func (d MetricDAO) toDomain() Metrics {
	m := Metrics{
		ID:    d.ID,
		MType: d.MetricType,
	}

	if d.Delta.Valid {
		v := d.Delta.Int64
		m.Delta = &v
	}
	if d.Value.Valid {
		v := d.Value.Float64
		m.Value = &v
	}
	if d.Hash.Valid {
		m.Hash = d.Hash.String
	}

	return m
}
