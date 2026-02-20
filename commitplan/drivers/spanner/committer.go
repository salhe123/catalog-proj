package spanner

import (
	"context"
	"fmt"

	"cloud.google.com/go/spanner"
	"github.com/user/commitplan"
)

// Committer implements commitplan.Committer for Google Cloud Spanner.
type Committer struct {
	client *spanner.Client
}

// NewCommitter creates a new Spanner committer.
func NewCommitter(client *spanner.Client) *Committer {
	return &Committer{client: client}
}

// Apply executes all mutations in the plan within a single Spanner transaction.
func (c *Committer) Apply(ctx context.Context, plan *commitplan.Plan) error {
	if plan.IsEmpty() {
		return nil
	}

	var mutations []*spanner.Mutation
	for _, m := range plan.Mutations() {
		sm, ok := m.(*spanner.Mutation)
		if !ok {
			return fmt.Errorf("commitplan/spanner: expected *spanner.Mutation, got %T", m)
		}
		mutations = append(mutations, sm)
	}

	_, err := c.client.Apply(ctx, mutations)
	return err
}
