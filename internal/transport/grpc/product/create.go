package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/user/catalog-proj/gen/product/v1"
	"github.com/user/catalog-proj/internal/app/product/usecases/create_product"
)

// CreateProduct handles the CreateProduct gRPC call.
func (h *Handler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductReply, error) {
	if err := validateCreateRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	num, denom, err := parsePrice(req.GetBasePrice())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid base_price format, expected numerator/denominator")
	}

	appReq := create_product.Request{
		Name:             req.GetName(),
		Description:      req.GetDescription(),
		Category:         req.GetCategory(),
		PriceNumerator:   num,
		PriceDenominator: denom,
	}

	productID, err := h.commands.CreateProduct.Execute(ctx, appReq)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.CreateProductReply{
		ProductId: productID,
	}, nil
}

func validateCreateRequest(req *pb.CreateProductRequest) error {
	if req.GetName() == "" {
		return errMissingField("name")
	}
	if req.GetCategory() == "" {
		return errMissingField("category")
	}
	if req.GetBasePrice() == "" {
		return errMissingField("base_price")
	}
	return nil
}
