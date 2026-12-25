package repository

import (
	"context"
	"errors"
	"sync"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
)

type MemStorage struct {
	lock    sync.RWMutex
	storage map[string]*models.Metrics
}

func NewMemStorage() *MemStorage {
	return &MemStorage{
		storage: make(map[string]*models.Metrics),
	}
}

func (s *MemStorage) SaveOrUpdate(_ context.Context, metric *models.Metrics) (bool, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.saveOrUpdate(metric), nil
}

func (s *MemStorage) Save(_ context.Context, t *models.Metrics) (bool, error) {
	if t == nil {
		return false, errors.New("metric is nil")
	}

	s.lock.Lock()
	defer s.lock.Unlock()

	if _, exists := s.storage[t.ID]; exists {
		return false, errors.New("metric already exists")
	}

	s.storage[t.ID] = cloneMetric(t)
	return true, nil
}

func (s *MemStorage) SaveAll(_ context.Context, metrics []models.Metrics) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	for _, metric := range metrics {
		if _, exists := s.storage[metric.ID]; exists {
			return errors.New("metric already exists")
		}
	}

	for i := range metrics {
		s.storage[metrics[i].ID] = cloneMetric(&metrics[i])
	}

	return nil
}

func (s *MemStorage) FindByID(_ context.Context, id string) (*models.Metrics, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.findByID(id), nil
}

func (s *MemStorage) FindAll(_ context.Context) ([]models.Metrics, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	result := make([]models.Metrics, 0, len(s.storage))
	for _, m := range s.storage {
		cloned := cloneMetric(m)
		if cloned != nil {
			result = append(result, *cloned)
		}
	}

	return result, nil
}

func (s *MemStorage) Update(_ context.Context, t *models.Metrics) (bool, error) {
	if t == nil {
		return false, errors.New("metric is nil")
	}

	s.lock.Lock()
	defer s.lock.Unlock()

	if _, exists := s.storage[t.ID]; !exists {
		return false, errors.New("metric not found")
	}

	s.storage[t.ID] = cloneMetric(t)
	return true, nil
}

func (s *MemStorage) DeleteByID(_ context.Context, id string) (bool, error) {

	s.lock.Lock()
	defer s.lock.Unlock()

	if _, exists := s.storage[id]; !exists {
		return false, errors.New("metric not exists")
	}

	delete(s.storage, id)
	return true, nil

}

func (s *MemStorage) UpdateAtomic(
	_ context.Context,
	incoming models.Metrics,
	updateRulesFn func(existing *models.Metrics) (*models.Metrics, error),
) (*models.Metrics, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	current := s.findByID(incoming.ID)

	updated, err := updateRulesFn(current)
	if err != nil {
		return nil, err
	}

	if updated != nil {
		s.saveOrUpdate(updated)
	}

	return cloneMetric(updated), nil
}

func (s *MemStorage) UpdateBatchAtomic(
	_ context.Context,
	incoming []models.Metrics,
	updateRulesFn func(existing *models.Metrics) (*models.Metrics, error),
) ([]*models.Metrics, error) {
	if len(incoming) == 0 {
		return nil, nil
	}

	s.lock.Lock()
	defer s.lock.Unlock()

	backups := make(map[string]*models.Metrics, len(incoming))
	existed := make(map[string]bool, len(incoming))

	rollback := func() {
		for id, wasPresent := range existed {
			if !wasPresent {
				delete(s.storage, id)
			} else {
				s.saveOrUpdate(backups[id])
			}
		}
	}

	result := make([]*models.Metrics, 0, len(incoming))
	for i := range incoming {
		id := incoming[i].ID
		current := s.findByID(id)

		if _, seen := existed[id]; !seen {
			existed[id] = current != nil
			if current != nil {
				backups[id] = cloneMetric(current)
			}
		}

		updated, err := updateRulesFn(current)
		if err != nil {
			rollback()
			return nil, err
		}

		if updated != nil {
			s.saveOrUpdate(updated)
			result = append(result, cloneMetric(updated))
		}
	}

	return result, nil
}

func (s *MemStorage) saveOrUpdate(metric *models.Metrics) bool {
	if metric == nil {
		return false
	}
	s.storage[metric.ID] = cloneMetric(metric)
	return true
}

func (s *MemStorage) findByID(id string) *models.Metrics {
	m, ok := s.storage[id]
	if !ok {
		return nil
	}
	return cloneMetric(m)
}

func cloneMetric(m *models.Metrics) *models.Metrics {
	if m == nil {
		return nil
	}
	copied := *m
	if m.Delta != nil {
		d := *m.Delta
		copied.Delta = &d
	}
	if m.Value != nil {
		v := *m.Value
		copied.Value = &v
	}
	return &copied
}
