package domain

import "time"

type DomainEvent interface {
	EventType() string
	OccurredAt() time.Time
	AggregateID() string
}

type baseEvent struct {
	aggregateID string
	occurredAt  time.Time
}

func (e baseEvent) OccurredAt() time.Time { return e.occurredAt }
func (e baseEvent) AggregateID() string   { return e.aggregateID }

type ProductCreatedEvent struct {
	baseEvent
	Name     string
	Category string
}

func (e *ProductCreatedEvent) EventType() string { return "product.created" }

type ProductUpdatedEvent struct {
	baseEvent
	UpdatedFields []string
}

func (e *ProductUpdatedEvent) EventType() string { return "product.updated" }

type ProductActivatedEvent struct {
	baseEvent
}

func (e *ProductActivatedEvent) EventType() string { return "product.activated" }

type ProductDeactivatedEvent struct {
	baseEvent
}

func (e *ProductDeactivatedEvent) EventType() string { return "product.deactivated" }

type ProductArchivedEvent struct {
	baseEvent
}

func (e *ProductArchivedEvent) EventType() string { return "product.archived" }

type DiscountAppliedEvent struct {
	baseEvent
	Percentage int64
	StartDate  time.Time
	EndDate    time.Time
}

func (e *DiscountAppliedEvent) EventType() string { return "discount.applied" }

type DiscountRemovedEvent struct {
	baseEvent
}

func (e *DiscountRemovedEvent) EventType() string { return "discount.removed" }
