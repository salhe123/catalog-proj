package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/user/catalog-proj/gen/product/v1"
	"github.com/user/catalog-proj/internal/app/product/usecases/apply_discount"
	"github.com/user/catalog-proj/internal/app/product/usecases/remove_discount"
)

// ApplyDiscount handles the ApplyDiscount gRPC call.
func (h *Handler) ApplyDiscount(ctx context.Context, req *pb.ApplyDiscountRequest) (*pb.ApplyDiscountReply, error) {
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}
	if req.GetPercentage() == 0 {
		return nil, status.Error(codes.InvalidArgument, "percentage is required")
	}
	if req.GetStartDate() == nil {
		return nil, status.Error(codes.InvalidArgument, "start_date is required")
	}
	if req.GetEndDate() == nil {
		return nil, status.Error(codes.InvalidArgument, "end_date is required")
	}

	appReq := apply_discount.Request{
		ProductID:  req.GetProductId(),
		Percentage: req.GetPercentage(),
		StartDate:  req.GetStartDate().AsTime(),
		EndDate:    req.GetEndDate().AsTime(),
	}

	if err := h.commands.ApplyDiscount.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.ApplyDiscountReply{}, nil
}

// RemoveDiscount handles the RemoveDiscount gRPC call.
func (h *Handler) RemoveDiscount(ctx context.Context, req *pb.RemoveDiscountRequest) (*pb.RemoveDiscountReply, error) {
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	appReq := remove_discount.Request{
		ProductID: req.GetProductId(),
	}

	if err := h.commands.RemoveDiscount.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.RemoveDiscountReply{}, nil
}
