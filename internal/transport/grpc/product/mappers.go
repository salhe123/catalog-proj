package product

import (
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/user/catalog-proj/gen/product/v1"
	"github.com/user/catalog-proj/internal/app/product/queries/get_product"
	"github.com/user/catalog-proj/internal/app/product/queries/list_products"
	"github.com/user/catalog-proj/internal/app/product/usecases/activate_product"
	"github.com/user/catalog-proj/internal/app/product/usecases/deactivate_product"
)

func mapProductDTOToProto(dto *get_product.ProductDTO) *pb.ProductInfo {
	info := &pb.ProductInfo{
		Id:             dto.ID,
		Name:           dto.Name,
		Description:    dto.Description,
		Category:       dto.Category,
		BasePrice:      dto.BasePrice,
		EffectivePrice: dto.EffectivePrice,
		Status:         dto.Status,
		CreatedAt:      timestamppb.New(dto.CreatedAt),
		UpdatedAt:      timestamppb.New(dto.UpdatedAt),
	}
	if dto.DiscountPercent != nil {
		info.DiscountPercent = dto.DiscountPercent
	}
	return info
}

func mapProductItemToProto(item *list_products.ProductItemDTO) *pb.ProductInfo {
	info := &pb.ProductInfo{
		Id:             item.ID,
		Name:           item.Name,
		Category:       item.Category,
		BasePrice:      item.BasePrice,
		EffectivePrice: item.EffectivePrice,
		Status:         item.Status,
		CreatedAt:      timestamppb.New(item.CreatedAt),
	}
	if item.DiscountPercent != nil {
		info.DiscountPercent = item.DiscountPercent
	}
	return info
}

func parsePrice(price string) (int64, int64, error) {
	parts := strings.SplitN(price, "/", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid price format")
	}
	num, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	denom, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	return num, denom, nil
}

func activate_product_req(id string) activate_product.Request {
	return activate_product.Request{ProductID: id}
}

func deactivate_product_req(id string) deactivate_product.Request {
	return deactivate_product.Request{ProductID: id}
}

func errMissingField(field string) error {
	return fmt.Errorf("%s is required", field)
}
