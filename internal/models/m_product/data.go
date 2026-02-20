package m_product

import (
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
)

// Data represents a product row in Spanner.
type Data struct {
	ProductID            string              `spanner:"product_id"`
	Name                 string              `spanner:"name"`
	Description          spanner.NullString  `spanner:"description"`
	Category             string              `spanner:"category"`
	BasePriceNumerator   int64               `spanner:"base_price_numerator"`
	BasePriceDenominator int64               `spanner:"base_price_denominator"`
	DiscountPercent      spanner.NullNumeric `spanner:"discount_percent"`
	DiscountStartDate    spanner.NullTime    `spanner:"discount_start_date"`
	DiscountEndDate      spanner.NullTime    `spanner:"discount_end_date"`
	Status               string              `spanner:"status"`
	CreatedAt            time.Time           `spanner:"created_at"`
	UpdatedAt            time.Time           `spanner:"updated_at"`
	ArchivedAt           spanner.NullTime    `spanner:"archived_at"`
}

// InsertMut creates an insert mutation for a product.
func InsertMut(data *Data) *spanner.Mutation {
	return spanner.InsertMap(TableName, map[string]interface{}{
		ProductID:            data.ProductID,
		Name:                 data.Name,
		Description:          data.Description,
		Category:             data.Category,
		BasePriceNumerator:   data.BasePriceNumerator,
		BasePriceDenominator: data.BasePriceDenominator,
		DiscountPercent:      data.DiscountPercent,
		DiscountStartDate:    data.DiscountStartDate,
		DiscountEndDate:      data.DiscountEndDate,
		Status:               data.Status,
		CreatedAt:            data.CreatedAt,
		UpdatedAt:            data.UpdatedAt,
		ArchivedAt:           data.ArchivedAt,
	})
}

// UpdateMut creates an update mutation for given fields.
func UpdateMut(productID string, fields map[string]interface{}) *spanner.Mutation {
	fields[ProductID] = productID
	return spanner.UpdateMap(TableName, fields)
}

// ToNullNumeric converts an int64 to a Spanner NullNumeric.
func ToNullNumeric(val int64) spanner.NullNumeric {
	return spanner.NullNumeric{
		Numeric: *big.NewRat(val, 1),
		Valid:   true,
	}
}

// NullNullNumeric returns a null NullNumeric.
func NullNullNumeric() spanner.NullNumeric {
	return spanner.NullNumeric{Valid: false}
}
