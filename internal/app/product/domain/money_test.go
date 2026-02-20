package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/user/catalog-proj/internal/app/product/domain"
)

func TestNewMoney(t *testing.T) {
	m, err := domain.NewMoney(1999, 100)
	require.NoError(t, err)
	assert.Equal(t, int64(1999), m.Numerator())
	assert.Equal(t, int64(100), m.Denominator())
	assert.Equal(t, "19.99", m.String())
}

func TestNewMoney_ZeroDenominator(t *testing.T) {
	_, err := domain.NewMoney(100, 0)
	assert.ErrorIs(t, err, domain.ErrInvalidMoney)
}

func TestNewMoney_NegativePrice(t *testing.T) {
	_, err := domain.NewMoney(-100, 1)
	assert.ErrorIs(t, err, domain.ErrNegativePrice)
}

func TestMoney_ApplyDiscount(t *testing.T) {
	m := domain.MustNewMoney(10000, 100)

	discounted := m.ApplyDiscount(20)

	// $100 * 0.80 = $80.00
	expected := domain.MustNewMoney(80, 1)
	assert.True(t, expected.Equal(discounted), "expected %s, got %s", expected, discounted)
}

func TestMoney_ApplyDiscount_50Percent(t *testing.T) {
	m := domain.MustNewMoney(1999, 100)

	discounted := m.ApplyDiscount(50)

	// $19.99 * 0.50 = $9.995
	expected := domain.MustNewMoney(1999, 200)
	assert.True(t, expected.Equal(discounted), "expected %s, got %s", expected, discounted)
}

func TestMoney_Equal(t *testing.T) {
	m1 := domain.MustNewMoney(1999, 100)
	m2 := domain.MustNewMoney(1999, 100)
	m3 := domain.MustNewMoney(2000, 100)

	assert.True(t, m1.Equal(m2))
	assert.False(t, m1.Equal(m3))
}

func TestMoney_IsZero(t *testing.T) {
	zero := domain.MustNewMoney(0, 1)
	nonZero := domain.MustNewMoney(100, 1)

	assert.True(t, zero.IsZero())
	assert.False(t, nonZero.IsZero())
}
