package list_products

import (
	"context"
	"fmt"

	"github.com/user/catalog-proj/internal/app/product/contracts"
)

// Query implements the list products query.
type Query struct {
	readModel contracts.ProductReadModel
}

// NewQuery creates a new list products query handler.
func NewQuery(readModel contracts.ProductReadModel) *Query {
	return &Query{readModel: readModel}
}

// Execute returns a paginated list of active products.
func (q *Query) Execute(ctx context.Context, category string, pageSize int32, pageToken string) (*ProductListDTO, error) {
	filter := contracts.ListFilter{
		Category:  category,
		PageSize:  pageSize,
		PageToken: pageToken,
	}

	views, nextToken, err := q.readModel.ListProducts(ctx, filter)
	if err != nil {
		return nil, err
	}

	items := make([]*ProductItemDTO, 0, len(views))
	for _, view := range views {
		items = append(items, mapViewToItem(view))
	}

	return &ProductListDTO{
		Products:      items,
		NextPageToken: nextToken,
	}, nil
}

func mapViewToItem(view *contracts.ProductView) *ProductItemDTO {
	return &ProductItemDTO{
		ID:              view.ID,
		Name:            view.Name,
		Category:        view.Category,
		BasePrice:       formatPrice(view.BasePriceNumerator, view.BasePriceDenominator),
		EffectivePrice:  formatPrice(view.EffectivePriceNum, view.EffectivePriceDenom),
		DiscountPercent: view.DiscountPercent,
		Status:          view.Status,
		CreatedAt:       view.CreatedAt,
	}
}

func formatPrice(num, denom int64) string {
	if denom == 0 {
		return "0.00"
	}
	f := float64(num) / float64(denom)
	return fmt.Sprintf("%.2f", f)
}
