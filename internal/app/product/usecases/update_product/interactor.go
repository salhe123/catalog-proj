package update_product

import (
	"context"

	"github.com/user/catalog-proj/internal/app/product/contracts"
	"github.com/user/catalog-proj/internal/pkg/clock"
	"github.com/user/commitplan"
)

type Request struct {
	ProductID   string
	Name        string
	Description string
	Category    string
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

// Execute updates product details and persists changes atomically.
func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	if err := product.UpdateDetails(req.Name, req.Description, req.Category, it.clock.Now()); err != nil {
		return err
	}

	plan := commitplan.NewPlan()

	if mut := it.repo.UpdateMut(product); mut != nil {
		plan.Add(mut)
	}

	for _, event := range product.DomainEvents() {
		plan.Add(it.outboxRepo.InsertEventMut(event))
	}

	if !plan.IsEmpty() {
		if err := it.committer.Apply(ctx, plan); err != nil {
			return err
		}
	}

	return nil
}
