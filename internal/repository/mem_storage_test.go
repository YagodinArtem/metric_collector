package repository

import (
	"context"
	"errors"
	"sync"
	"testing"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemStorage_SaveOrUpdate(t *testing.T) {

	storage := NewMemStorage()

	testMetrics := getTestMetricSlice

	for _, metrics := range testMetrics() {
		_, err := storage.SaveOrUpdate(context.Background(), &metrics)

		assert.NoError(t, err)

		stored, err := storage.FindByID(context.Background(), metrics.ID)

		assert.NoError(t, err)

		assert.NotNil(t, stored)

		assert.Equal(t, metrics.Value, stored.Value)
		assert.Equal(t, metrics.Delta, stored.Delta)

	}

}

func TestMemStorage_SaveAll(t *testing.T) {
	storage := NewMemStorage()

	testMetrics := getTestMetricSlice()
	err := storage.SaveAll(context.Background(), testMetrics)

	assert.NoError(t, err)

	for _, metric := range testMetrics {

		stored, _ := storage.FindByID(context.Background(), metric.ID)

		assert.NotNil(t, stored)
	}

}

func TestMemStorage_UpdateAtomic(t *testing.T) {
	storage := NewMemStorage()
	val := 64.0

	testMetric := models.Metrics{
		ID:    "test_metric2",
		MType: "gauge",
		Delta: nil,
		Value: &val,
		Hash:  "",
	}

	_, _ = storage.Save(context.Background(), &testMetric)

	atomic, err := storage.UpdateAtomic(context.Background(), testMetric, func(existing *models.Metrics) (*models.Metrics, error) {

		if existing.Value == nil {
			return nil, errors.New("gauge metric value is nil")
		}
		// only for test purposes
		newVal := *existing.Value * *existing.Value
		existing.Value = &newVal

		return existing, nil

	})

	assert.NoError(t, err)

	assert.Equal(t, val*val, *atomic.Value)

}

func TestMemStorage_UpdateAtomic_ConcurrentCounter(t *testing.T) {
	storage := NewMemStorage()

	metric := models.Metrics{
		ID:    "concurrent_counter",
		MType: "counter",
		Delta: new(int64(1)),
		Value: nil,
		Hash:  "",
	}
	const goroutines = 128

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for range goroutines {
		go func() {
			defer wg.Done()

			_, err := storage.UpdateAtomic(context.Background(), metric, func(existing *models.Metrics) (*models.Metrics, error) {
				if existing == nil {
					delta := int64(1)
					return &models.Metrics{
						ID:    metric.ID,
						MType: models.Counter,
						Delta: &delta,
					}, nil
				}

				var cur int64
				if existing.Delta != nil {
					cur = *existing.Delta
				}
				newDelta := cur + 1
				existing.Delta = &newDelta
				return existing, nil
			})
			assert.NoError(t, err)
		}()
	}

	wg.Wait()

	res, err := storage.FindByID(context.Background(), metric.ID)
	require.NoError(t, err)
	require.NotNil(t, res)
	require.NotNil(t, res.Delta)
	assert.Equal(t, int64(goroutines), *res.Delta)
}

func getTestMetricSlice() []models.Metrics {

	val := 128.1112
	val2 := 64.0
	val3 := 512.0
	val4 := int64(128)
	return []models.Metrics{
		{
			ID:    "test_metric",
			MType: "gauge",
			Delta: nil,
			Value: &val,
			Hash:  "",
		},
		{
			ID:    "test_metric2",
			MType: "gauge",
			Delta: nil,
			Value: &val2,
			Hash:  "",
		},
		{
			ID:    "test_metric3",
			MType: "gauge",
			Delta: nil,
			Value: &val3,
			Hash:  "",
		},

		{
			ID:    "test_metric4",
			MType: "counter",
			Delta: &val4,
			Value: nil,
			Hash:  "",
		},
	}
}
