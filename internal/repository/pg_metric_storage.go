package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/YagodinArtem/metric_collector.git/internal/db"
	models "github.com/YagodinArtem/metric_collector.git/internal/model"
)

const defaultQueryTimeout = 5 * time.Second

type PGMetricStorage struct {
	dbClient db.DatabaseClient
}

func NewPGMetricStorage(dbClient db.DatabaseClient) *PGMetricStorage {
	return &PGMetricStorage{dbClient: dbClient}
}

type metricDAO struct {
	ID         string
	Created    time.Time
	Updated    sql.NullTime
	MetricType string
	Delta      sql.NullInt64
	Value      sql.NullFloat64
	Hash       sql.NullString
}

func toDAO(m *models.Metrics) metricDAO {
	dao := metricDAO{
		ID:         m.ID,
		MetricType: m.MType,
	}
	if m.Delta != nil {
		dao.Delta = sql.NullInt64{Int64: *m.Delta, Valid: true}
	}
	if m.Value != nil {
		dao.Value = sql.NullFloat64{Float64: *m.Value, Valid: true}
	}
	if m.Hash != "" {
		dao.Hash = sql.NullString{String: m.Hash, Valid: true}
	}
	return dao
}

func (d metricDAO) toDomain() *models.Metrics {
	m := &models.Metrics{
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

func (p *PGMetricStorage) SaveOrUpdate(ctx context.Context, t *models.Metrics) (bool, error) {
	dao := toDAO(t)

	const query = `
		INSERT INTO metrics (id, created, updated, metric_type, delta, value, hash)
		VALUES ($1, NOW(), NOW(), $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			updated     = NOW(),
			metric_type = EXCLUDED.metric_type,
			delta       = EXCLUDED.delta,
			value       = EXCLUDED.value,
			hash        = EXCLUDED.hash
	`

	res, err := p.dbClient.Exec(ctx, defaultQueryTimeout, query,
		dao.ID, dao.MetricType, dao.Delta, dao.Value, dao.Hash,
	)
	if err != nil {
		return false, fmt.Errorf("save or update metric %s: %w", t.ID, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

func (p *PGMetricStorage) Save(ctx context.Context, t *models.Metrics) (bool, error) {
	dao := toDAO(t)

	const query = `
		INSERT INTO metrics (id, created, updated, metric_type, delta, value, hash)
		VALUES ($1, NOW(), NOW(), $2, $3, $4, $5)
	`

	res, err := p.dbClient.Exec(ctx, defaultQueryTimeout, query,
		dao.ID, dao.MetricType, dao.Delta, dao.Value, dao.Hash,
	)
	if err != nil {
		return false, fmt.Errorf("save metric %s: %w", t.ID, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

func (p *PGMetricStorage) SaveAll(ctx context.Context, types []models.Metrics) error {
	if len(types) == 0 {
		return nil
	}

	qCtx, cancel := context.WithTimeout(ctx, defaultQueryTimeout*2)
	defer cancel()

	tx, err := p.dbClient.BeginTx(qCtx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	const query = `
		INSERT INTO metrics (id, created, updated, metric_type, delta, value, hash)
		VALUES ($1, NOW(), NOW(), $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			updated     = NOW(),
			metric_type = EXCLUDED.metric_type,
			delta       = EXCLUDED.delta,
			value       = EXCLUDED.value,
			hash        = EXCLUDED.hash
	`

	stmt, err := tx.PrepareContext(qCtx, query)
	if err != nil {
		return fmt.Errorf("prepare batch statement: %w", err)
	}
	defer func(stmt *sql.Stmt) {
		_ = stmt.Close()
	}(stmt)

	for i := range types {
		dao := toDAO(&types[i])
		if _, err := stmt.ExecContext(qCtx, dao.ID, dao.MetricType, dao.Delta, dao.Value, dao.Hash); err != nil {
			return fmt.Errorf("exec batch item %s: %w", dao.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit batch tx: %w", err)
	}
	return nil
}

func (p *PGMetricStorage) FindByID(ctx context.Context, id string) (*models.Metrics, error) {
	const query = `
		SELECT id, created, updated, metric_type, delta, value, hash
		FROM metrics
		WHERE id = $1
	`

	var dao metricDAO
	err := p.dbClient.QueryRow(ctx, defaultQueryTimeout, query, id).Scan(
		&dao.ID, &dao.Created, &dao.Updated, &dao.MetricType, &dao.Delta, &dao.Value, &dao.Hash,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find metric by id %s: %w", id, err)
	}

	return dao.toDomain(), nil
}

func (p *PGMetricStorage) FindAll(ctx context.Context) ([]models.Metrics, error) {
	const query = `
		SELECT id, created, updated, metric_type, delta, value, hash
		FROM metrics
		ORDER BY id
	`

	rows, err := p.dbClient.Query(ctx, defaultQueryTimeout, query)
	if err != nil {
		return nil, fmt.Errorf("find all metrics: %w", err)
	}
	defer func(rows *sql.Rows) {
		_ = rows.Close()
	}(rows)

	var result []models.Metrics
	for rows.Next() {
		var dao metricDAO
		if err := rows.Scan(
			&dao.ID, &dao.Created, &dao.Updated, &dao.MetricType, &dao.Delta, &dao.Value, &dao.Hash,
		); err != nil {
			return nil, fmt.Errorf("scan metric row: %w", err)
		}
		result = append(result, *dao.toDomain())
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metric rows: %w", err)
	}

	return result, nil
}

func (p *PGMetricStorage) Update(ctx context.Context, t *models.Metrics) (bool, error) {
	dao := toDAO(t)

	const query = `
		UPDATE metrics
		SET updated     = NOW(),
		    metric_type = $2,
		    delta       = $3,
		    value       = $4,
		    hash        = $5
		WHERE id = $1
	`

	res, err := p.dbClient.Exec(ctx, defaultQueryTimeout, query,
		dao.ID, dao.MetricType, dao.Delta, dao.Value, dao.Hash,
	)
	if err != nil {
		return false, fmt.Errorf("update metric %s: %w", t.ID, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

func (p *PGMetricStorage) DeleteByID(ctx context.Context, id string) (bool, error) {
	const query = `DELETE FROM metrics WHERE id = $1`

	res, err := p.dbClient.Exec(ctx, defaultQueryTimeout, query, id)
	if err != nil {
		return false, fmt.Errorf("delete metric %s: %w", id, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

func (p *PGMetricStorage) UpdateAtomic(
	ctx context.Context,
	incoming models.Metrics,
	updateRulesFn func(existing *models.Metrics) (*models.Metrics, error),
) (*models.Metrics, error) {
	qCtx, cancel := context.WithTimeout(ctx, defaultQueryTimeout)
	defer cancel()

	tx, err := p.dbClient.BeginTx(qCtx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin atomic tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	updatedMetric, err := updateMetricTx(qCtx, tx, incoming.ID, updateRulesFn)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit atomic tx: %w", err)
	}

	return updatedMetric, nil
}

func (p *PGMetricStorage) UpdateBatchAtomic(
	ctx context.Context,
	incoming []models.Metrics,
	updateRulesFn func(existing *models.Metrics) (*models.Metrics, error),
) ([]*models.Metrics, error) {
	if len(incoming) == 0 {
		return nil, nil
	}

	qCtx, cancel := context.WithTimeout(ctx, defaultQueryTimeout)
	defer cancel()

	tx, err := p.dbClient.BeginTx(qCtx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin batch atomic tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	result := make([]*models.Metrics, 0, len(incoming))
	for i := range incoming {
		updatedMetric, err := updateMetricTx(qCtx, tx, incoming[i].ID, updateRulesFn)
		if err != nil {
			return nil, err
		}
		if updatedMetric != nil {
			result = append(result, updatedMetric)
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit batch atomic tx: %w", err)
	}

	return result, nil
}

func updateMetricTx(
	ctx context.Context,
	tx *sql.Tx,
	id string,
	updateRulesFn func(existing *models.Metrics) (*models.Metrics, error),
) (*models.Metrics, error) {
	const selectQuery = `
		SELECT id, created, updated, metric_type, delta, value, hash
		FROM metrics
		WHERE id = $1
		FOR UPDATE
	`

	var dao metricDAO
	var existing *models.Metrics

	err := tx.QueryRowContext(ctx, selectQuery, id).Scan(
		&dao.ID, &dao.Created, &dao.Updated, &dao.MetricType, &dao.Delta, &dao.Value, &dao.Hash,
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("select metric for update %s: %w", id, err)
	}
	if err == nil {
		existing = dao.toDomain()
	}

	updatedMetric, err := updateRulesFn(existing)
	if err != nil {
		return nil, err
	}
	if updatedMetric == nil {
		return nil, nil
	}

	updatedDAO := toDAO(updatedMetric)

	const upsertQuery = `
		INSERT INTO metrics (id, created, updated, metric_type, delta, value, hash)
		VALUES ($1, NOW(), NOW(), $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			updated     = NOW(),
			metric_type = EXCLUDED.metric_type,
			delta       = EXCLUDED.delta,
			value       = EXCLUDED.value,
			hash        = EXCLUDED.hash
	`

	if _, err = tx.ExecContext(ctx, upsertQuery,
		updatedDAO.ID, updatedDAO.MetricType, updatedDAO.Delta, updatedDAO.Value, updatedDAO.Hash,
	); err != nil {
		return nil, fmt.Errorf("upsert atomic metric %s: %w", id, err)
	}

	return updatedMetric, nil
}
