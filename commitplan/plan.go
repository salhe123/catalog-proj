package commitplan

// Mutation represents a database mutation that can be applied atomically.
type Mutation interface{}

// Plan collects mutations to be applied atomically in a single transaction.
type Plan struct {
	mutations []Mutation
}

// NewPlan creates a new empty commit plan.
func NewPlan() *Plan {
	return &Plan{}
}

// Add appends a mutation to the plan. Nil mutations are ignored.
func (p *Plan) Add(mut Mutation) {
	if mut != nil {
		p.mutations = append(p.mutations, mut)
	}
}

// Mutations returns all mutations in the plan.
func (p *Plan) Mutations() []Mutation {
	return p.mutations
}

// IsEmpty returns true if the plan has no mutations.
func (p *Plan) IsEmpty() bool {
	return len(p.mutations) == 0
}
