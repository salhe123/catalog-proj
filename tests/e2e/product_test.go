package e2e

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	database "cloud.google.com/go/spanner/admin/database/apiv1"
	databasepb "cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
	instance "cloud.google.com/go/spanner/admin/instance/apiv1"
	instancepb "cloud.google.com/go/spanner/admin/instance/apiv1/instancepb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/user/catalog-proj/internal/app/product/domain"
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
	"github.com/user/commitplan"
	spannerdriver "github.com/user/commitplan/drivers/spanner"
)

var (
	testClient     *spanner.Client
	testCommitter  commitplan.Committer
	testRepo       *repo.ProductRepo
	testOutboxRepo *repo.OutboxRepo
	testReadModel  *repo.ReadModel
	testClock      clock.Clock
	testNow        = time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	project := envOrDefault("SPANNER_PROJECT", "test-project")
	inst := envOrDefault("SPANNER_INSTANCE", "test-instance")
	db := "catalog_test_" + fmt.Sprintf("%d", time.Now().UnixNano()%10000)

	// Create instance (idempotent on emulator)
	instanceAdmin, err := instance.NewInstanceAdminClient(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create instance admin: %v\n", err)
		os.Exit(1)
	}
	defer instanceAdmin.Close()

	op, _ := instanceAdmin.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
		Parent:     "projects/" + project,
		InstanceId: inst,
		Instance: &instancepb.Instance{
			Config:      "projects/" + project + "/instanceConfigs/emulator-config",
			DisplayName: "Test Instance",
			NodeCount:   1,
		},
	})
	if op != nil {
		op.Wait(ctx)
	}

	// Create database with schema
	dbAdmin, err := database.NewDatabaseAdminClient(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create database admin: %v\n", err)
		os.Exit(1)
	}
	defer dbAdmin.Close()

	dbPath := fmt.Sprintf("projects/%s/instances/%s", project, inst)
	dbOp, err := dbAdmin.CreateDatabase(ctx, &databasepb.CreateDatabaseRequest{
		Parent:          dbPath,
		CreateStatement: "CREATE DATABASE `" + db + "`",
		ExtraStatements: []string{
			`CREATE TABLE products (
				product_id STRING(36) NOT NULL,
				name STRING(255) NOT NULL,
				description STRING(MAX),
				category STRING(100) NOT NULL,
				base_price_numerator INT64 NOT NULL,
				base_price_denominator INT64 NOT NULL,
				discount_percent NUMERIC,
				discount_start_date TIMESTAMP,
				discount_end_date TIMESTAMP,
				status STRING(20) NOT NULL,
				created_at TIMESTAMP NOT NULL,
				updated_at TIMESTAMP NOT NULL,
				archived_at TIMESTAMP,
			) PRIMARY KEY (product_id)`,
			`CREATE TABLE outbox_events (
				event_id STRING(36) NOT NULL,
				event_type STRING(100) NOT NULL,
				aggregate_id STRING(36) NOT NULL,
				payload JSON NOT NULL,
				status STRING(20) NOT NULL,
				created_at TIMESTAMP NOT NULL,
				processed_at TIMESTAMP,
			) PRIMARY KEY (event_id)`,
			`CREATE INDEX idx_outbox_status ON outbox_events(status, created_at)`,
			`CREATE INDEX idx_products_category ON products(category, status)`,
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create database: %v\n", err)
		os.Exit(1)
	}
	if _, err := dbOp.Wait(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to wait for database creation: %v\n", err)
		os.Exit(1)
	}

	fullDBPath := fmt.Sprintf("projects/%s/instances/%s/databases/%s", project, inst, db)
	testClient, err = spanner.NewClient(ctx, fullDBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create Spanner client: %v\n", err)
		os.Exit(1)
	}
	defer testClient.Close()

	testCommitter = spannerdriver.NewCommitter(testClient)
	testRepo = repo.NewProductRepo(testClient)
	testOutboxRepo = repo.NewOutboxRepo()
	testReadModel = repo.NewReadModel(testClient)
	testClock = clock.FixedClock{Time: testNow}

	os.Exit(m.Run())
}

func TestProductCreationFlow(t *testing.T) {
	ctx := context.Background()

	createUC := create_product.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)

	productID, err := createUC.Execute(ctx, create_product.Request{
		Name:             "Test Product",
		Description:      "A great product",
		Category:         "electronics",
		PriceNumerator:   1999,
		PriceDenominator: 100,
	})
	require.NoError(t, err)
	require.NotEmpty(t, productID)

	// Verify via read model
	getQ := get_product.NewQuery(testReadModel)
	dto, err := getQ.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "Test Product", dto.Name)
	assert.Equal(t, "A great product", dto.Description)
	assert.Equal(t, "electronics", dto.Category)
	assert.Equal(t, "19.99", dto.BasePrice)
	assert.Equal(t, "draft", dto.Status)

	// Verify outbox event
	events := getOutboxEvents(t, ctx, productID)
	require.GreaterOrEqual(t, len(events), 1)
	assert.Equal(t, "product.created", events[0].EventType)
}

func TestProductUpdateFlow(t *testing.T) {
	ctx := context.Background()

	productID := createTestProduct(t, ctx)

	updateUC := update_product.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	err := updateUC.Execute(ctx, update_product.Request{
		ProductID:   productID,
		Name:        "Updated Product",
		Description: "Updated description",
		Category:    "books",
	})
	require.NoError(t, err)

	getQ := get_product.NewQuery(testReadModel)
	dto, err := getQ.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Product", dto.Name)
	assert.Equal(t, "Updated description", dto.Description)
	assert.Equal(t, "books", dto.Category)
}

func TestProductActivationDeactivation(t *testing.T) {
	ctx := context.Background()

	productID := createTestProduct(t, ctx)

	activateUC := activate_product.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	err := activateUC.Execute(ctx, activate_product.Request{ProductID: productID})
	require.NoError(t, err)

	getQ := get_product.NewQuery(testReadModel)
	dto, err := getQ.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "active", dto.Status)

	deactivateUC := deactivate_product.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	err = deactivateUC.Execute(ctx, deactivate_product.Request{ProductID: productID})
	require.NoError(t, err)

	dto, err = getQ.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "inactive", dto.Status)
}

func TestDiscountApplicationFlow(t *testing.T) {
	ctx := context.Background()

	productID := createTestProduct(t, ctx)

	// Activate first
	activateUC := activate_product.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	require.NoError(t, activateUC.Execute(ctx, activate_product.Request{ProductID: productID}))

	// Apply 20% discount
	applyUC := apply_discount.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	err := applyUC.Execute(ctx, apply_discount.Request{
		ProductID:  productID,
		Percentage: 20,
		StartDate:  testNow.Add(-time.Hour),
		EndDate:    testNow.Add(24 * time.Hour),
	})
	require.NoError(t, err)

	// Verify effective price: $19.99 * 0.80 = $15.99 (approximately)
	getQ := get_product.NewQuery(testReadModel)
	dto, err := getQ.Execute(ctx, productID)
	require.NoError(t, err)
	assert.NotNil(t, dto.DiscountPercent)
	assert.Equal(t, int64(20), *dto.DiscountPercent)
	assert.Equal(t, "15.99", dto.EffectivePrice)

	// Verify outbox event for discount
	events := getOutboxEvents(t, ctx, productID)
	hasDiscountEvent := false
	for _, e := range events {
		if e.EventType == "discount.applied" {
			hasDiscountEvent = true
			break
		}
	}
	assert.True(t, hasDiscountEvent, "expected discount.applied event in outbox")
}

func TestRemoveDiscountFlow(t *testing.T) {
	ctx := context.Background()

	productID := createTestProduct(t, ctx)

	activateUC := activate_product.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	require.NoError(t, activateUC.Execute(ctx, activate_product.Request{ProductID: productID}))

	applyUC := apply_discount.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	require.NoError(t, applyUC.Execute(ctx, apply_discount.Request{
		ProductID:  productID,
		Percentage: 20,
		StartDate:  testNow.Add(-time.Hour),
		EndDate:    testNow.Add(24 * time.Hour),
	}))

	removeUC := remove_discount.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	err := removeUC.Execute(ctx, remove_discount.Request{ProductID: productID})
	require.NoError(t, err)

	getQ := get_product.NewQuery(testReadModel)
	dto, err := getQ.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Nil(t, dto.DiscountPercent)
	assert.Equal(t, dto.BasePrice, dto.EffectivePrice)
}

func TestBusinessRuleValidation_DiscountOnInactiveProduct(t *testing.T) {
	ctx := context.Background()

	productID := createTestProduct(t, ctx)

	applyUC := apply_discount.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	err := applyUC.Execute(ctx, apply_discount.Request{
		ProductID:  productID,
		Percentage: 20,
		StartDate:  testNow.Add(-time.Hour),
		EndDate:    testNow.Add(24 * time.Hour),
	})
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestBusinessRuleValidation_ActivateArchivedProduct(t *testing.T) {
	ctx := context.Background()

	productID := createTestProduct(t, ctx)

	// Activate then archive
	activateUC := activate_product.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	require.NoError(t, activateUC.Execute(ctx, activate_product.Request{ProductID: productID}))

	// Archive directly via domain (no usecase for archive in gRPC, test via repo)
	product, err := testRepo.GetByID(ctx, productID)
	require.NoError(t, err)
	require.NoError(t, product.Archive(testNow))

	plan := commitplan.NewPlan()
	plan.Add(testRepo.UpdateMut(product))
	for _, event := range product.DomainEvents() {
		plan.Add(testOutboxRepo.InsertEventMut(event))
	}
	require.NoError(t, testCommitter.Apply(ctx, plan))

	// Try to activate archived product
	err = activateUC.Execute(ctx, activate_product.Request{ProductID: productID})
	assert.ErrorIs(t, err, domain.ErrProductArchived)
}

func TestListProducts(t *testing.T) {
	ctx := context.Background()

	// Create and activate multiple products
	activateUC := activate_product.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)

	for i := 0; i < 3; i++ {
		id := createTestProductWithCategory(t, ctx, "listing-test")
		require.NoError(t, activateUC.Execute(ctx, activate_product.Request{ProductID: id}))
	}

	listQ := list_products.NewQuery(testReadModel)
	result, err := listQ.Execute(ctx, "listing-test", 10, "")
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(result.Products), 3)
}

// Helpers

func createTestProduct(t *testing.T, ctx context.Context) string {
	t.Helper()
	return createTestProductWithCategory(t, ctx, "electronics")
}

func createTestProductWithCategory(t *testing.T, ctx context.Context, category string) string {
	t.Helper()
	createUC := create_product.NewInteractor(testRepo, testOutboxRepo, testCommitter, testClock)
	id, err := createUC.Execute(ctx, create_product.Request{
		Name:             "Test Product",
		Description:      "Description",
		Category:         category,
		PriceNumerator:   1999,
		PriceDenominator: 100,
	})
	require.NoError(t, err)
	return id
}

type outboxEvent struct {
	EventType string
}

func getOutboxEvents(t *testing.T, ctx context.Context, aggregateID string) []outboxEvent {
	t.Helper()
	stmt := spanner.Statement{
		SQL:    "SELECT event_type FROM outbox_events WHERE aggregate_id = @id ORDER BY created_at",
		Params: map[string]interface{}{"id": aggregateID},
	}
	iter := testClient.Single().Query(ctx, stmt)
	defer iter.Stop()

	var events []outboxEvent
	err := iter.Do(func(row *spanner.Row) error {
		var eventType string
		if err := row.Columns(&eventType); err != nil {
			return err
		}
		events = append(events, outboxEvent{EventType: eventType})
		return nil
	})
	require.NoError(t, err)
	return events
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
