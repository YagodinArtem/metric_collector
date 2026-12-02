package repository

import (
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

func (s *MemStorage) SaveOrUpdate(metric *models.Metrics) (bool, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.saveOrUpdate(metric), nil
}

func (s *MemStorage) Save(t *models.Metrics) (bool, error) {

	s.lock.Lock()
	defer s.lock.Unlock()

	if _, exists := s.storage[t.ID]; exists {
		return false, errors.New("metric already exists")
	}

	s.storage[t.ID] = t

	return true, nil
}

func (s *MemStorage) SaveAll(metrics []models.Metrics) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	for _, metric := range metrics {
		if _, exists := s.storage[metric.ID]; exists {
			return errors.New("metric already exists")
		}
	}

	for i := range metrics {
		s.storage[metrics[i].ID] = &metrics[i]
	}

	return nil
}

func (s *MemStorage) FindByID(id string) (*models.Metrics, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.findByID(id), nil
}

func (s *MemStorage) FindAll() ([]models.Metrics, error) {

	s.lock.RLock()
	defer s.lock.RUnlock()

	result := make([]models.Metrics, 0, len(s.storage))

	for _, metrics := range s.storage {
		result = append(result, *metrics)
	}

	return result, nil

}

func (s *MemStorage) Update(t *models.Metrics) (bool, error) {

	s.lock.Lock()
	defer s.lock.Unlock()

	if t == nil {
		return false, errors.New("metric is nil")
	}
	if _, exists := s.storage[t.ID]; !exists {
		return false, errors.New("metric not found by id")
	}

	s.storage[t.ID] = t
	return true, nil

}

func (s *MemStorage) DeleteByID(id string) (bool, error) {

	s.lock.Lock()
	defer s.lock.Unlock()

	if _, exists := s.storage[id]; !exists {
		return false, errors.New("metric not exists")
	}

	delete(s.storage, id)
	return true, nil

}

func (s *MemStorage) UpdateAtomic(id string, updateRulesFn func(existing *models.Metrics) (*models.Metrics, error)) (*models.Metrics, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	current := s.findByID(id)

	updated, err := updateRulesFn(current)
	if err != nil {
		return nil, err
	}

	if updated != nil {
		s.saveOrUpdate(updated)
	}

	return cloneMetric(updated), nil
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
