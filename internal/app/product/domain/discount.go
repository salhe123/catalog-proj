package domain

import "time"

type Discount struct {
	percentage int64
	startDate  time.Time
	endDate    time.Time
}

// NewDiscount creates a new discount with validation.
func NewDiscount(percentage int64, startDate, endDate time.Time) (*Discount, error) {
	if percentage <= 0 || percentage > 100 {
		return nil, ErrInvalidDiscountPercentage
	}
	if !endDate.After(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}
	return &Discount{
		percentage: percentage,
		startDate:  startDate,
		endDate:    endDate,
	}, nil
}

func ReconstructDiscount(percentage int64, startDate, endDate time.Time) *Discount {
	return &Discount{
		percentage: percentage,
		startDate:  startDate,
		endDate:    endDate,
	}
}

func (d *Discount) Percentage() int64 {
	return d.percentage
}

func (d *Discount) StartDate() time.Time {
	return d.startDate
}

func (d *Discount) EndDate() time.Time {
	return d.endDate
}

func (d *Discount) IsValidAt(t time.Time) bool {
	return !t.Before(d.startDate) && !t.After(d.endDate)
}
