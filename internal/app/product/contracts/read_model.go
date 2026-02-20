package contracts

import (
	"context"
	"time"
)

// ListFilter defines filtering and pagination for product listing.
type ListFilter struct {
	Category  string
	PageSize  int32
	PageToken string
}

// ProductView represents a read-optimized product projection.
type ProductView struct {
	ID                   string
	Name                 string
	Description          string
	Category             string
	BasePriceNumerator   int64
	BasePriceDenominator int64
	DiscountPercent      *int64
	EffectivePriceNum    int64
	EffectivePriceDenom  int64
	Status               string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// ProductReadModel defines the interface for product read queries.
type ProductReadModel interface {
	GetProductByID(ctx context.Context, id string) (*ProductView, error)
	ListProducts(ctx context.Context, filter ListFilter) ([]*ProductView, string, error)
}
