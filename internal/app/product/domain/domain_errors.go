package domain

import "errors"

var (
	ErrProductNotFound           = errors.New("product not found")
	ErrProductNotActive          = errors.New("product is not active")
	ErrProductAlreadyActive      = errors.New("product is already active")
	ErrProductAlreadyInactive    = errors.New("product is already inactive")
	ErrProductArchived           = errors.New("product is archived")
	ErrInvalidProductName        = errors.New("invalid product name")
	ErrInvalidProductCategory    = errors.New("invalid product category")
	ErrInvalidMoney              = errors.New("invalid money value")
	ErrNegativePrice             = errors.New("price cannot be negative")
	ErrInvalidDiscountPercentage = errors.New("discount percentage must be between 1 and 100")
	ErrInvalidDiscountPeriod     = errors.New("discount end date must be after start date")
	ErrDiscountAlreadyActive     = errors.New("product already has an active discount")
	ErrNoActiveDiscount          = errors.New("product has no active discount")
)
