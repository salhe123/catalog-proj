package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/user/catalog-proj/internal/app/product/domain"
)

var now = time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

func TestNewProduct(t *testing.T) {
	price := domain.MustNewMoney(1999, 100)

	product, err := domain.NewProduct("Test Product", "A description", "electronics", price, now)
	require.NoError(t, err)

	assert.NotEmpty(t, product.ID())
	assert.Equal(t, "Test Product", product.Name())
	assert.Equal(t, "A description", product.Description())
	assert.Equal(t, "electronics", product.Category())
	assert.True(t, price.Equal(product.BasePrice()))
	assert.Equal(t, domain.ProductStatusDraft, product.Status())
	assert.Nil(t, product.Discount())

	events := product.DomainEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "product.created", events[0].EventType())
}

func TestNewProduct_InvalidName(t *testing.T) {
	price := domain.MustNewMoney(1999, 100)
	_, err := domain.NewProduct("", "desc", "cat", price, now)
	assert.ErrorIs(t, err, domain.ErrInvalidProductName)
}

func TestNewProduct_InvalidCategory(t *testing.T) {
	price := domain.MustNewMoney(1999, 100)
	_, err := domain.NewProduct("name", "desc", "", price, now)
	assert.ErrorIs(t, err, domain.ErrInvalidProductCategory)
}

func TestProduct_Activate(t *testing.T) {
	product := createDraftProduct(t)

	err := product.Activate(now)
	require.NoError(t, err)
	assert.Equal(t, domain.ProductStatusActive, product.Status())
	assert.True(t, product.Changes().Dirty(domain.FieldStatus))
}

func TestProduct_Activate_AlreadyActive(t *testing.T) {
	product := createActiveProduct(t)

	err := product.Activate(now)
	assert.ErrorIs(t, err, domain.ErrProductAlreadyActive)
}

func TestProduct_Deactivate(t *testing.T) {
	product := createActiveProduct(t)

	err := product.Deactivate(now)
	require.NoError(t, err)
	assert.Equal(t, domain.ProductStatusInactive, product.Status())
}

func TestProduct_Deactivate_AlreadyInactive(t *testing.T) {
	product := createDraftProduct(t)

	err := product.Deactivate(now)
	assert.ErrorIs(t, err, domain.ErrProductAlreadyInactive)
}

func TestProduct_Archive(t *testing.T) {
	product := createActiveProduct(t)

	err := product.Archive(now)
	require.NoError(t, err)
	assert.Equal(t, domain.ProductStatusArchived, product.Status())
	assert.NotNil(t, product.ArchivedAt())
}

func TestProduct_Archive_AlreadyArchived(t *testing.T) {
	product := createActiveProduct(t)
	require.NoError(t, product.Archive(now))

	err := product.Archive(now)
	assert.ErrorIs(t, err, domain.ErrProductArchived)
}

func TestProduct_UpdateDetails(t *testing.T) {
	product := createActiveProduct(t)

	err := product.UpdateDetails("New Name", "New Desc", "books", now)
	require.NoError(t, err)

	assert.Equal(t, "New Name", product.Name())
	assert.Equal(t, "New Desc", product.Description())
	assert.Equal(t, "books", product.Category())
	assert.True(t, product.Changes().Dirty(domain.FieldName))
	assert.True(t, product.Changes().Dirty(domain.FieldDescription))
	assert.True(t, product.Changes().Dirty(domain.FieldCategory))
}

func TestProduct_UpdateDetails_Archived(t *testing.T) {
	product := createActiveProduct(t)
	require.NoError(t, product.Archive(now))

	err := product.UpdateDetails("New Name", "", "", now)
	assert.ErrorIs(t, err, domain.ErrProductArchived)
}

func TestProduct_ApplyDiscount(t *testing.T) {
	product := createActiveProduct(t)
	start := now.Add(-time.Hour)
	end := now.Add(24 * time.Hour)

	discount, err := domain.NewDiscount(20, start, end)
	require.NoError(t, err)

	err = product.ApplyDiscount(discount, now)
	require.NoError(t, err)

	assert.NotNil(t, product.Discount())
	assert.Equal(t, int64(20), product.Discount().Percentage())
	assert.True(t, product.Changes().Dirty(domain.FieldDiscount))
}

func TestProduct_ApplyDiscount_NotActive(t *testing.T) {
	product := createDraftProduct(t)
	start := now.Add(-time.Hour)
	end := now.Add(24 * time.Hour)

	discount, err := domain.NewDiscount(20, start, end)
	require.NoError(t, err)

	err = product.ApplyDiscount(discount, now)
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestProduct_ApplyDiscount_AlreadyActive(t *testing.T) {
	product := createActiveProduct(t)
	start := now.Add(-time.Hour)
	end := now.Add(24 * time.Hour)

	discount1, _ := domain.NewDiscount(20, start, end)
	require.NoError(t, product.ApplyDiscount(discount1, now))

	// Clear events from first apply
	product.DomainEvents()

	discount2, _ := domain.NewDiscount(30, start, end)
	err := product.ApplyDiscount(discount2, now)
	assert.ErrorIs(t, err, domain.ErrDiscountAlreadyActive)
}

func TestProduct_RemoveDiscount(t *testing.T) {
	product := createActiveProduct(t)
	start := now.Add(-time.Hour)
	end := now.Add(24 * time.Hour)

	discount, _ := domain.NewDiscount(20, start, end)
	require.NoError(t, product.ApplyDiscount(discount, now))
	product.DomainEvents() // clear events

	err := product.RemoveDiscount(now)
	require.NoError(t, err)
	assert.Nil(t, product.Discount())
}

func TestProduct_RemoveDiscount_NoDiscount(t *testing.T) {
	product := createActiveProduct(t)

	err := product.RemoveDiscount(now)
	assert.ErrorIs(t, err, domain.ErrNoActiveDiscount)
}

func TestProduct_EffectivePrice_NoDiscount(t *testing.T) {
	price := domain.MustNewMoney(1999, 100)
	product := createActiveProductWithPrice(t, price)

	effective := product.EffectivePrice(now)
	assert.True(t, price.Equal(effective))
}

func TestProduct_EffectivePrice_WithDiscount(t *testing.T) {
	// $19.99 with 20% discount = $15.992
	price := domain.MustNewMoney(1999, 100)
	product := createActiveProductWithPrice(t, price)

	start := now.Add(-time.Hour)
	end := now.Add(24 * time.Hour)
	discount, _ := domain.NewDiscount(20, start, end)
	require.NoError(t, product.ApplyDiscount(discount, now))

	effective := product.EffectivePrice(now)
	expected := domain.MustNewMoney(1999*80, 100*100) // 1999/100 * 80/100
	assert.True(t, expected.Equal(effective), "expected %s, got %s", expected, effective)
}

// Helpers

func createDraftProduct(t *testing.T) *domain.Product {
	t.Helper()
	price := domain.MustNewMoney(1999, 100)
	product, err := domain.NewProduct("Test Product", "Description", "electronics", price, now)
	require.NoError(t, err)
	product.DomainEvents()
	return product
}

func createActiveProduct(t *testing.T) *domain.Product {
	t.Helper()
	product := createDraftProduct(t)
	require.NoError(t, product.Activate(now))
	product.DomainEvents()
	return product
}

func createActiveProductWithPrice(t *testing.T, price *domain.Money) *domain.Product {
	t.Helper()
	product, err := domain.NewProduct("Test Product", "Description", "electronics", price, now)
	require.NoError(t, err)
	require.NoError(t, product.Activate(now))
	product.DomainEvents()
	return product
}
