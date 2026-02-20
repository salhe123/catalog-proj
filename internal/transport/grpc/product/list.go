package product

import (
	"context"

	pb "github.com/user/catalog-proj/gen/product/v1"
)

// ListProducts handles the ListProducts gRPC call.
func (h *Handler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsReply, error) {
	result, err := h.queries.ListProducts.Execute(ctx, req.GetCategory(), req.GetPageSize(), req.GetPageToken())
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	products := make([]*pb.ProductInfo, 0, len(result.Products))
	for _, item := range result.Products {
		products = append(products, mapProductItemToProto(item))
	}

	return &pb.ListProductsReply{
		Products:      products,
		NextPageToken: result.NextPageToken,
	}, nil
}
