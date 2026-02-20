package domain

import (
	"crypto/rand"
	"fmt"
	"time"
)

type ProductStatus string

const (
	ProductStatusDraft    ProductStatus = "draft"
	ProductStatusActive   ProductStatus = "active"
	ProductStatusInactive ProductStatus = "inactive"
	ProductStatusArchived ProductStatus = "archived"
)

const (
	FieldName        = "name"
	FieldDescription = "description"
	FieldCategory    = "category"
	FieldBasePrice   = "base_price"
	FieldDiscount    = "discount"
	FieldStatus      = "status"
	FieldArchivedAt  = "archived_at"
)

type ChangeTracker struct {
	dirtyFields map[string]bool
}

func NewChangeTracker() *ChangeTracker {
	return &ChangeTracker{dirtyFields: make(map[string]bool)}
}

func (ct *ChangeTracker) MarkDirty(field string) {
	ct.dirtyFields[field] = true
}

func (ct *ChangeTracker) Dirty(field string) bool {
	return ct.dirtyFields[field]
}

func (ct *ChangeTracker) HasChanges() bool {
	return len(ct.dirtyFields) > 0
}

type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   *Money
	discount    *Discount
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
	archivedAt  *time.Time
	changes     *ChangeTracker
	events      []DomainEvent
}

func NewProduct(name, description, category string, basePrice *Money, now time.Time) (*Product, error) {
	if name == "" {
		return nil, ErrInvalidProductName
	}
	if category == "" {
		return nil, ErrInvalidProductCategory
	}

	id := generateID()
	p := &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		status:      ProductStatusDraft,
		createdAt:   now,
		updatedAt:   now,
		changes:     NewChangeTracker(),
	}

	p.events = append(p.events, &ProductCreatedEvent{
		baseEvent: baseEvent{aggregateID: id, occurredAt: now},
		Name:      name,
		Category:  category,
	})

	return p, nil
}

func ReconstructProduct(
	id, name, description, category string,
	basePrice *Money,
	discount *Discount,
	status ProductStatus,
	createdAt, updatedAt time.Time,
	archivedAt *time.Time,
) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		archivedAt:  archivedAt,
		changes:     NewChangeTracker(),
	}
}

func (p *Product) UpdateDetails(name, description, category string, now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}

	var updatedFields []string

	if name != "" && name != p.name {
		p.name = name
		p.changes.MarkDirty(FieldName)
		updatedFields = append(updatedFields, FieldName)
	}

	if description != p.description {
		p.description = description
		p.changes.MarkDirty(FieldDescription)
		updatedFields = append(updatedFields, FieldDescription)
	}

	if category != "" && category != p.category {
		p.category = category
		p.changes.MarkDirty(FieldCategory)
		updatedFields = append(updatedFields, FieldCategory)
	}

	if len(updatedFields) > 0 {
		p.updatedAt = now
		p.events = append(p.events, &ProductUpdatedEvent{
			baseEvent:     baseEvent{aggregateID: p.id, occurredAt: now},
			UpdatedFields: updatedFields,
		})
	}

	return nil
}

func (p *Product) Activate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status == ProductStatusActive {
		return ErrProductAlreadyActive
	}

	p.status = ProductStatusActive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductActivatedEvent{
		baseEvent: baseEvent{aggregateID: p.id, occurredAt: now},
	})
	return nil
}

func (p *Product) Deactivate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status == ProductStatusInactive || p.status == ProductStatusDraft {
		return ErrProductAlreadyInactive
	}

	p.status = ProductStatusInactive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductDeactivatedEvent{
		baseEvent: baseEvent{aggregateID: p.id, occurredAt: now},
	})
	return nil
}

func (p *Product) Archive(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}

	p.status = ProductStatusArchived
	p.archivedAt = &now
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)
	p.events = append(p.events, &ProductArchivedEvent{
		baseEvent: baseEvent{aggregateID: p.id, occurredAt: now},
	})
	return nil
}

// ApplyDiscount adds a discount to the product.
func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}
	if p.discount != nil && p.discount.IsValidAt(now) {
		return ErrDiscountAlreadyActive
	}
	if !discount.IsValidAt(now) {
		return ErrInvalidDiscountPeriod
	}

	p.discount = discount
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountAppliedEvent{
		baseEvent:  baseEvent{aggregateID: p.id, occurredAt: now},
		Percentage: discount.Percentage(),
		StartDate:  discount.StartDate(),
		EndDate:    discount.EndDate(),
	})
	return nil
}

// RemoveDiscount removes the current discount from the product.
func (p *Product) RemoveDiscount(now time.Time) error {
	if p.discount == nil {
		return ErrNoActiveDiscount
	}

	p.discount = nil
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountRemovedEvent{
		baseEvent: baseEvent{aggregateID: p.id, occurredAt: now},
	})
	return nil
}

// EffectivePrice calculates the current price considering any active discount.
func (p *Product) EffectivePrice(now time.Time) *Money {
	if p.discount != nil && p.discount.IsValidAt(now) {
		return p.basePrice.ApplyDiscount(p.discount.Percentage())
	}
	return p.basePrice
}

func (p *Product) ID() string              { return p.id }
func (p *Product) Name() string            { return p.name }
func (p *Product) Description() string     { return p.description }
func (p *Product) Category() string        { return p.category }
func (p *Product) BasePrice() *Money       { return p.basePrice }
func (p *Product) Discount() *Discount     { return p.discount }
func (p *Product) Status() ProductStatus   { return p.status }
func (p *Product) CreatedAt() time.Time    { return p.createdAt }
func (p *Product) UpdatedAt() time.Time    { return p.updatedAt }
func (p *Product) ArchivedAt() *time.Time  { return p.archivedAt }
func (p *Product) Changes() *ChangeTracker { return p.changes }

func (p *Product) DomainEvents() []DomainEvent {
	events := p.events
	p.events = nil
	return events
}

func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
