package create_product

import (
	"context"

	"github.com/user/catalog-proj/internal/app/product/contracts"
	"github.com/user/catalog-proj/internal/app/product/domain"
	"github.com/user/catalog-proj/internal/pkg/clock"
	"github.com/user/commitplan"
)

type Request struct {
	Name             string
	Description      string
	Category         string
	PriceNumerator   int64
	PriceDenominator int64
}

type Interactor struct {
	repo       contracts.ProductRepository
	outboxRepo contracts.OutboxRepository
	committer  commitplan.Committer
	clock      clock.Clock
}

func NewInteractor(
	repo contracts.ProductRepository,
	outboxRepo contracts.OutboxRepository,
	committer commitplan.Committer,
	clock clock.Clock,
) *Interactor {
	return &Interactor{
		repo:       repo,
		outboxRepo: outboxRepo,
		committer:  committer,
		clock:      clock,
	}
}

func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	basePrice, err := domain.NewMoney(req.PriceNumerator, req.PriceDenominator)
	if err != nil {
		return "", err
	}

	product, err := domain.NewProduct(req.Name, req.Description, req.Category, basePrice, it.clock.Now())
	if err != nil {
		return "", err
	}

	plan := commitplan.NewPlan()

	plan.Add(it.repo.InsertMut(product))

	for _, event := range product.DomainEvents() {
		plan.Add(it.outboxRepo.InsertEventMut(event))
	}

	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}

	return product.ID(), nil
}
