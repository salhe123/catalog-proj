package committer

import (
	"context"

	"github.com/user/commitplan"
)

type PlanCommitter struct {
	inner commitplan.Committer
}

func NewPlanCommitter(c commitplan.Committer) *PlanCommitter {
	return &PlanCommitter{inner: c}
}

func (pc *PlanCommitter) Apply(ctx context.Context, plan *commitplan.Plan) error {
	return pc.inner.Apply(ctx, plan)
}

func NewPlan() *commitplan.Plan {
	return commitplan.NewPlan()
}
