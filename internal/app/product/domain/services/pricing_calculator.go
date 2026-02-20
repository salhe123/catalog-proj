package services

import (
	"math/big"
	"time"

	"github.com/user/catalog-proj/internal/app/product/domain"
)

// PricingCalculator is a domain service for price calculations.
type PricingCalculator struct{}

// NewPricingCalculator creates a new pricing calculator.
func NewPricingCalculator() *PricingCalculator {
	return &PricingCalculator{}
}

// CalculateEffectivePrice returns the effective price considering any active discount.
func (pc *PricingCalculator) CalculateEffectivePrice(product *domain.Product, now time.Time) *domain.Money {
	return product.EffectivePrice(now)
}

// CalculateSavings returns the savings from the current discount.
func (pc *PricingCalculator) CalculateSavings(product *domain.Product, now time.Time) *domain.Money {
	base := product.BasePrice().Amount()
	effective := product.EffectivePrice(now).Amount()
	savings := new(big.Rat).Sub(base, effective)
	return domain.NewMoneyFromRat(savings)
}
