package repository

import (
	"errors"
	"sync"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/YagodinArtem/metric_collector.git/internal/service"
)

type MemStorage struct {
	lock    sync.RWMutex
	storage map[string]*models.Metrics
	isTx    bool
}

func NewMemStorage() *MemStorage {
	return &MemStorage{
		storage: make(map[string]*models.Metrics),
	}
}

func (s *MemStorage) SaveOrUpdate(t *models.Metrics) (bool, error) {

	if !s.isTx {
		s.lock.Lock()
		defer s.lock.Unlock()
	}

	if _, exists := s.storage[t.ID]; exists {
		s.storage[t.ID] = t
		return true, nil
	}

	s.storage[t.ID] = t

	return true, nil
}

func (s *MemStorage) Save(t *models.Metrics) (bool, error) {

	if !s.isTx {
		s.lock.Lock()
		defer s.lock.Unlock()
	}

	if _, exists := s.storage[t.ID]; exists {
		return false, errors.New("metric already exists")
	}

	s.storage[t.ID] = t

	return true, nil
}

func (s *MemStorage) SaveAll(metrics []models.Metrics) error {
	if !s.isTx {
		s.lock.Lock()
		defer s.lock.Unlock()
	}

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

	if !s.isTx {
		s.lock.RLock()
		defer s.lock.RUnlock()
	}

	metric, exist := s.storage[id]

	if exist {
		return metric, nil
	}

	return nil, nil

}

func (s *MemStorage) FindAll() ([]models.Metrics, error) {

	if !s.isTx {
		s.lock.RLock()
		defer s.lock.RUnlock()
	}

	result := make([]models.Metrics, 0, len(s.storage))

	for _, metrics := range s.storage {
		result = append(result, *metrics)
	}

	return result, nil

}

func (s *MemStorage) Update(t *models.Metrics) (bool, error) {

	if !s.isTx {
		s.lock.Lock()
		defer s.lock.Unlock()
	}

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

	if !s.isTx {
		s.lock.Lock()
		defer s.lock.Unlock()
	}

	if _, exists := s.storage[id]; !exists {
		return false, errors.New("metric not exists")
	}

	delete(s.storage, id)
	return true, nil

}

func (s *MemStorage) WithTx(fn func(tx service.Repository[models.Metrics, string]) error) error {

	if s.isTx {
		return fn(s)
	}

	s.lock.Lock()
	defer s.lock.Unlock()

	txRepo := &MemStorage{
		storage: s.storage,
		isTx:    true,
	}

	return fn(txRepo)
}

