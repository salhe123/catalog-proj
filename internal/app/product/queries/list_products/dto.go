package list_products

import "time"

// ProductItemDTO represents a single product in the list.
type ProductItemDTO struct {
	ID              string
	Name            string
	Category        string
	BasePrice       string
	EffectivePrice  string
	DiscountPercent *int64
	Status          string
	CreatedAt       time.Time
}

// ProductListDTO represents the output of the list products query.
type ProductListDTO struct {
	Products      []*ProductItemDTO
	NextPageToken string
}
