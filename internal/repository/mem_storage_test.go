package repository

import (
	"sync"
	"testing"

	models "github.com/YagodinArtem/metric_collector.git/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemStorage_UpdateAtomic_ConcurrentCounter(t *testing.T) {
	storage := NewMemStorage()
	metricID := "concurrent_counter"
	const goroutines = 128

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for range goroutines {
		go func() {
			defer wg.Done()

			_, err := storage.UpdateAtomic(metricID, func(existing *models.Metrics) (*models.Metrics, error) {
				if existing == nil {
					delta := int64(1)
					return &models.Metrics{
						ID:    metricID,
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

	res, err := storage.FindByID(metricID)
	require.NoError(t, err)
	require.NotNil(t, res)
	require.NotNil(t, res.Delta)
	assert.Equal(t, int64(goroutines), *res.Delta)
}
