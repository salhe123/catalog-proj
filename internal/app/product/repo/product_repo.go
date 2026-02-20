package repo

import (
	"context"
	"encoding/json"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"

	"github.com/user/catalog-proj/internal/app/product/contracts"
	"github.com/user/catalog-proj/internal/app/product/domain"
	"github.com/user/catalog-proj/internal/models/m_outbox"
	"github.com/user/catalog-proj/internal/models/m_product"
)

type ProductRepo struct {
	client *spanner.Client
}

func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{client: client}
}

func (r *ProductRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.TableName, spanner.Key{id}, m_product.AllColumns)
	if err != nil {
		if spanner.ErrCode(err) == codes.NotFound {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}

	var data m_product.Data
	if err := row.ToStruct(&data); err != nil {
		return nil, err
	}

	return mapDataToDomain(&data), nil
}

func (r *ProductRepo) InsertMut(product *domain.Product) *spanner.Mutation {
	data := mapDomainToData(product)
	return m_product.InsertMut(data)
}

// UpdateMut returns a mutation to update changed fields.
func (r *ProductRepo) UpdateMut(product *domain.Product) *spanner.Mutation {
	updates := make(map[string]interface{})

	if product.Changes().Dirty(domain.FieldName) {
		updates[m_product.Name] = product.Name()
	}
	if product.Changes().Dirty(domain.FieldDescription) {
		updates[m_product.Description] = spanner.NullString{StringVal: product.Description(), Valid: true}
	}
	if product.Changes().Dirty(domain.FieldCategory) {
		updates[m_product.Category] = product.Category()
	}
	if product.Changes().Dirty(domain.FieldStatus) {
		updates[m_product.Status] = string(product.Status())
	}
	if product.Changes().Dirty(domain.FieldDiscount) {
		if d := product.Discount(); d != nil {
			updates[m_product.DiscountPercent] = m_product.ToNullNumeric(d.Percentage())
			updates[m_product.DiscountStartDate] = spanner.NullTime{Time: d.StartDate(), Valid: true}
			updates[m_product.DiscountEndDate] = spanner.NullTime{Time: d.EndDate(), Valid: true}
		} else {
			updates[m_product.DiscountPercent] = m_product.NullNullNumeric()
			updates[m_product.DiscountStartDate] = spanner.NullTime{Valid: false}
			updates[m_product.DiscountEndDate] = spanner.NullTime{Valid: false}
		}
	}
	if product.Changes().Dirty(domain.FieldArchivedAt) {
		if at := product.ArchivedAt(); at != nil {
			updates[m_product.ArchivedAt] = spanner.NullTime{Time: *at, Valid: true}
		} else {
			updates[m_product.ArchivedAt] = spanner.NullTime{Valid: false}
		}
	}

	if len(updates) == 0 {
		return nil
	}

	updates[m_product.UpdatedAt] = product.UpdatedAt()
	return m_product.UpdateMut(product.ID(), updates)
}

func mapDomainToData(p *domain.Product) *m_product.Data {
	data := &m_product.Data{
		ProductID:            p.ID(),
		Name:                 p.Name(),
		Description:          spanner.NullString{StringVal: p.Description(), Valid: true},
		Category:             p.Category(),
		BasePriceNumerator:   p.BasePrice().Numerator(),
		BasePriceDenominator: p.BasePrice().Denominator(),
		Status:               string(p.Status()),
		CreatedAt:            p.CreatedAt(),
		UpdatedAt:            p.UpdatedAt(),
	}

	if d := p.Discount(); d != nil {
		data.DiscountPercent = m_product.ToNullNumeric(d.Percentage())
		data.DiscountStartDate = spanner.NullTime{Time: d.StartDate(), Valid: true}
		data.DiscountEndDate = spanner.NullTime{Time: d.EndDate(), Valid: true}
	}

	if at := p.ArchivedAt(); at != nil {
		data.ArchivedAt = spanner.NullTime{Time: *at, Valid: true}
	}

	return data
}

func mapDataToDomain(data *m_product.Data) *domain.Product {
	basePrice, _ := domain.NewMoney(data.BasePriceNumerator, data.BasePriceDenominator)

	var discount *domain.Discount
	if data.DiscountPercent.Valid && data.DiscountStartDate.Valid && data.DiscountEndDate.Valid {
		pct := extractPercentage(data)
		discount = domain.ReconstructDiscount(pct, data.DiscountStartDate.Time, data.DiscountEndDate.Time)
	}

	var archivedAt *time.Time
	if data.ArchivedAt.Valid {
		archivedAt = &data.ArchivedAt.Time
	}

	return domain.ReconstructProduct(
		data.ProductID,
		data.Name,
		data.Description.StringVal,
		data.Category,
		basePrice,
		discount,
		domain.ProductStatus(data.Status),
		data.CreatedAt,
		data.UpdatedAt,
		archivedAt,
	)
}

func extractPercentage(data *m_product.Data) int64 {
	pct := data.DiscountPercent.Numeric.Num().Int64()
	if data.DiscountPercent.Numeric.Denom().Int64() != 1 {
		f, _ := data.DiscountPercent.Numeric.Float64()
		pct = int64(f)
	}
	return pct
}

type OutboxRepo struct{}

func NewOutboxRepo() *OutboxRepo {
	return &OutboxRepo{}
}

func (r *OutboxRepo) InsertEventMut(event domain.DomainEvent) *spanner.Mutation {
	payload, _ := json.Marshal(map[string]interface{}{
		"event_type":   event.EventType(),
		"aggregate_id": event.AggregateID(),
		"occurred_at":  event.OccurredAt(),
	})

	data := &m_outbox.Data{
		EventID:     uuid.New().String(),
		EventType:   event.EventType(),
		AggregateID: event.AggregateID(),
		Payload:     spanner.NullJSON{Value: json.RawMessage(payload), Valid: true},
		Status:      m_outbox.StatusPending,
		CreatedAt:   event.OccurredAt(),
	}

	return m_outbox.InsertMut(data)
}

type ReadModel struct {
	client *spanner.Client
}

// NewReadModel creates a new read model backed by Spanner.
func NewReadModel(client *spanner.Client) *ReadModel {
	return &ReadModel{client: client}
}

// GetProductByID returns a product view by ID.
func (rm *ReadModel) GetProductByID(ctx context.Context, id string) (*contracts.ProductView, error) {
	row, err := rm.client.Single().ReadRow(ctx, m_product.TableName, spanner.Key{id}, m_product.AllColumns)
	if err != nil {
		if spanner.ErrCode(err) == codes.NotFound {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}

	var data m_product.Data
	if err := row.ToStruct(&data); err != nil {
		return nil, err
	}

	return mapDataToView(&data), nil
}

// ListProducts returns filtered and paginated product views.
func (rm *ReadModel) ListProducts(ctx context.Context, filter contracts.ListFilter) ([]*contracts.ProductView, string, error) {
	pageSize := filter.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	stmt := spanner.Statement{
		SQL: buildListSQL(filter),
		Params: map[string]interface{}{
			"status": "active",
			"limit":  int64(pageSize + 1),
		},
	}

	if filter.Category != "" {
		stmt.Params["category"] = filter.Category
	}
	if filter.PageToken != "" {
		stmt.Params["page_token"] = filter.PageToken
	}

	iter := rm.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var views []*contracts.ProductView
	err := iter.Do(func(row *spanner.Row) error {
		var data m_product.Data
		if err := row.ToStruct(&data); err != nil {
			return err
		}
		views = append(views, mapDataToView(&data))
		return nil
	})
	if err != nil {
		return nil, "", err
	}

	var nextToken string
	if len(views) > int(pageSize) {
		nextToken = views[pageSize].ID
		views = views[:pageSize]
	}

	return views, nextToken, nil
}

func buildListSQL(filter contracts.ListFilter) string {
	sql := "SELECT " + allColumnsSQL() + " FROM " + m_product.TableName + " WHERE status = @status"
	if filter.Category != "" {
		sql += " AND category = @category"
	}
	if filter.PageToken != "" {
		sql += " AND product_id > @page_token"
	}
	sql += " ORDER BY product_id ASC LIMIT @limit"
	return sql
}

func allColumnsSQL() string {
	result := ""
	for i, col := range m_product.AllColumns {
		if i > 0 {
			result += ", "
		}
		result += col
	}
	return result
}

func mapDataToView(data *m_product.Data) *contracts.ProductView {
	view := &contracts.ProductView{
		ID:                   data.ProductID,
		Name:                 data.Name,
		Description:          data.Description.StringVal,
		Category:             data.Category,
		BasePriceNumerator:   data.BasePriceNumerator,
		BasePriceDenominator: data.BasePriceDenominator,
		Status:               data.Status,
		CreatedAt:            data.CreatedAt,
		UpdatedAt:            data.UpdatedAt,
	}

	view.EffectivePriceNum = data.BasePriceNumerator
	view.EffectivePriceDenom = data.BasePriceDenominator

	if data.DiscountPercent.Valid {
		pct := extractPercentage(data)
		view.DiscountPercent = &pct

		basePrice, _ := domain.NewMoney(data.BasePriceNumerator, data.BasePriceDenominator)
		effective := basePrice.ApplyDiscount(pct)
		view.EffectivePriceNum = effective.Numerator()
		view.EffectivePriceDenom = effective.Denominator()
	}

	return view
}
