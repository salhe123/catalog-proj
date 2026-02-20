package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/user/catalog-proj/internal/app/product/domain"
)

func TestNewDiscount(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC)

	d, err := domain.NewDiscount(20, start, end)
	require.NoError(t, err)

	assert.Equal(t, int64(20), d.Percentage())
	assert.Equal(t, start, d.StartDate())
	assert.Equal(t, end, d.EndDate())
}

func TestNewDiscount_InvalidPercentage_Zero(t *testing.T) {
	start := time.Now()
	end := start.Add(24 * time.Hour)

	_, err := domain.NewDiscount(0, start, end)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscountPercentage)
}

func TestNewDiscount_InvalidPercentage_Over100(t *testing.T) {
	start := time.Now()
	end := start.Add(24 * time.Hour)

	_, err := domain.NewDiscount(101, start, end)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscountPercentage)
}

func TestNewDiscount_InvalidPeriod(t *testing.T) {
	start := time.Now()
	end := start.Add(-1 * time.Hour)

	_, err := domain.NewDiscount(20, start, end)
	assert.ErrorIs(t, err, domain.ErrInvalidDiscountPeriod)
}

func TestDiscount_IsValidAt(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC)

	d, _ := domain.NewDiscount(20, start, end)

	assert.True(t, d.IsValidAt(time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)))

	assert.True(t, d.IsValidAt(start))
	assert.True(t, d.IsValidAt(end))

	assert.False(t, d.IsValidAt(time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)))

	assert.False(t, d.IsValidAt(time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)))
}
