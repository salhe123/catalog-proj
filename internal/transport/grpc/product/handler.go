package product

import (
	"github.com/user/catalog-proj/internal/app/product/queries/get_product"
	"github.com/user/catalog-proj/internal/app/product/queries/list_products"
	"github.com/user/catalog-proj/internal/app/product/usecases/activate_product"
	"github.com/user/catalog-proj/internal/app/product/usecases/apply_discount"
	"github.com/user/catalog-proj/internal/app/product/usecases/create_product"
	"github.com/user/catalog-proj/internal/app/product/usecases/deactivate_product"
	"github.com/user/catalog-proj/internal/app/product/usecases/remove_discount"
	"github.com/user/catalog-proj/internal/app/product/usecases/update_product"
	pb "github.com/user/catalog-proj/gen/product/v1"
)

// Commands groups all command use case interactors.
type Commands struct {
	CreateProduct     *create_product.Interactor
	UpdateProduct     *update_product.Interactor
	ActivateProduct   *activate_product.Interactor
	DeactivateProduct *deactivate_product.Interactor
	ApplyDiscount     *apply_discount.Interactor
	RemoveDiscount    *remove_discount.Interactor
}

// Queries groups all query handlers.
type Queries struct {
	GetProduct   *get_product.Query
	ListProducts *list_products.Query
}

// Handler implements the gRPC ProductServiceServer interface.
type Handler struct {
	pb.UnimplementedProductServiceServer
	commands Commands
	queries  Queries
}

// NewHandler creates a new gRPC product handler.
func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{
		commands: commands,
		queries:  queries,
	}
}
