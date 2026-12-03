package repository

import (
	"errors"
	"testing"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestMemStorage_SaveOrUpdate(t *testing.T) {

	storage := NewMemStorage()

	testMetrics := getTestMetricSlice

	for _, metrics := range testMetrics() {
		_, err := storage.SaveOrUpdate(&metrics)

		assert.NoError(t, err)

		stored, err := storage.FindByID(metrics.ID)

		assert.NoError(t, err)

		assert.NotNil(t, stored)

		assert.Equal(t, metrics.Value, stored.Value)
		assert.Equal(t, metrics.Delta, stored.Delta)

	}

}

func TestMemStorage_SaveAll(t *testing.T) {
	storage := NewMemStorage()

	testMetrics := getTestMetricSlice()
	err := storage.SaveAll(testMetrics)

	assert.NoError(t, err)

	for _, metric := range testMetrics {

		stored, _ := storage.FindByID(metric.ID)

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

	_, _ = storage.Save(&testMetric)

	atomic, err := storage.UpdateAtomic(testMetric.ID, func(existing *models.Metrics) (*models.Metrics, error) {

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
