package contracts

import (
	"context"

	"cloud.google.com/go/spanner"
	"github.com/user/catalog-proj/internal/app/product/domain"
)

// ProductRepository defines the interface for product persistence.
type ProductRepository interface {
	GetByID(ctx context.Context, id string) (*domain.Product, error)
	InsertMut(product *domain.Product) *spanner.Mutation
	UpdateMut(product *domain.Product) *spanner.Mutation
}

// OutboxRepository defines the interface for outbox event persistence.
type OutboxRepository interface {
	InsertEventMut(event domain.DomainEvent) *spanner.Mutation
}
