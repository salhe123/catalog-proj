package services

import (
	"cloud.google.com/go/spanner"

	"github.com/user/catalog-proj/internal/app/product/queries/get_product"
	"github.com/user/catalog-proj/internal/app/product/queries/list_products"
	"github.com/user/catalog-proj/internal/app/product/repo"
	"github.com/user/catalog-proj/internal/app/product/usecases/activate_product"
	"github.com/user/catalog-proj/internal/app/product/usecases/apply_discount"
	"github.com/user/catalog-proj/internal/app/product/usecases/create_product"
	"github.com/user/catalog-proj/internal/app/product/usecases/deactivate_product"
	"github.com/user/catalog-proj/internal/app/product/usecases/remove_discount"
	"github.com/user/catalog-proj/internal/app/product/usecases/update_product"
	"github.com/user/catalog-proj/internal/pkg/clock"
	grpchandler "github.com/user/catalog-proj/internal/transport/grpc/product"
	"github.com/user/commitplan"
	spannerdriver "github.com/user/commitplan/drivers/spanner"
)

type Container struct {
	SpannerClient *spanner.Client
	Committer     commitplan.Committer
	Clock         clock.Clock

	ProductRepo *repo.ProductRepo
	OutboxRepo  *repo.OutboxRepo
	ReadModel   *repo.ReadModel

	CreateProduct     *create_product.Interactor
	UpdateProduct     *update_product.Interactor
	ActivateProduct   *activate_product.Interactor
	DeactivateProduct *deactivate_product.Interactor
	ApplyDiscount     *apply_discount.Interactor
	RemoveDiscount    *remove_discount.Interactor

	GetProduct   *get_product.Query
	ListProducts *list_products.Query

	GRPCHandler *grpchandler.Handler
}

func NewContainer(spannerClient *spanner.Client) *Container {
	c := &Container{}

	c.SpannerClient = spannerClient
	c.Committer = spannerdriver.NewCommitter(spannerClient)
	c.Clock = clock.RealClock{}

	c.ProductRepo = repo.NewProductRepo(spannerClient)
	c.OutboxRepo = repo.NewOutboxRepo()
	c.ReadModel = repo.NewReadModel(spannerClient)

	c.CreateProduct = create_product.NewInteractor(c.ProductRepo, c.OutboxRepo, c.Committer, c.Clock)
	c.UpdateProduct = update_product.NewInteractor(c.ProductRepo, c.OutboxRepo, c.Committer, c.Clock)
	c.ActivateProduct = activate_product.NewInteractor(c.ProductRepo, c.OutboxRepo, c.Committer, c.Clock)
	c.DeactivateProduct = deactivate_product.NewInteractor(c.ProductRepo, c.OutboxRepo, c.Committer, c.Clock)
	c.ApplyDiscount = apply_discount.NewInteractor(c.ProductRepo, c.OutboxRepo, c.Committer, c.Clock)
	c.RemoveDiscount = remove_discount.NewInteractor(c.ProductRepo, c.OutboxRepo, c.Committer, c.Clock)

	c.GetProduct = get_product.NewQuery(c.ReadModel)
	c.ListProducts = list_products.NewQuery(c.ReadModel)

	c.GRPCHandler = grpchandler.NewHandler(
		grpchandler.Commands{
			CreateProduct:     c.CreateProduct,
			UpdateProduct:     c.UpdateProduct,
			ActivateProduct:   c.ActivateProduct,
			DeactivateProduct: c.DeactivateProduct,
			ApplyDiscount:     c.ApplyDiscount,
			RemoveDiscount:    c.RemoveDiscount,
		},
		grpchandler.Queries{
			GetProduct:   c.GetProduct,
			ListProducts: c.ListProducts,
		},
	)

	return c
}
