package get_product

import (
	"context"
	"fmt"

	"github.com/user/catalog-proj/internal/app/product/contracts"
)

type Query struct {
	readModel contracts.ProductReadModel
}

func NewQuery(readModel contracts.ProductReadModel) *Query {
	return &Query{readModel: readModel}
}

func (q *Query) Execute(ctx context.Context, productID string) (*ProductDTO, error) {
	view, err := q.readModel.GetProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	return mapViewToDTO(view), nil
}

func mapViewToDTO(view *contracts.ProductView) *ProductDTO {
	return &ProductDTO{
		ID:              view.ID,
		Name:            view.Name,
		Description:     view.Description,
		Category:        view.Category,
		BasePrice:       formatPrice(view.BasePriceNumerator, view.BasePriceDenominator),
		EffectivePrice:  formatPrice(view.EffectivePriceNum, view.EffectivePriceDenom),
		DiscountPercent: view.DiscountPercent,
		Status:          view.Status,
		CreatedAt:       view.CreatedAt,
		UpdatedAt:       view.UpdatedAt,
	}
}

func formatPrice(num, denom int64) string {
	if denom == 0 {
		return "0.00"
	}
	f := float64(num) / float64(denom)
	return fmt.Sprintf("%.2f", f)
}
