package commitplan

import "context"

// Committer applies a commit plan atomically.
type Committer interface {
	Apply(ctx context.Context, plan *Plan) error
}
