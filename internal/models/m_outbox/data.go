package m_outbox

import (
	"time"

	"cloud.google.com/go/spanner"
)

const (
	StatusPending   = "pending"
	StatusProcessed = "processed"
)

// Data represents an outbox event row in Spanner.
type Data struct {
	EventID     string           `spanner:"event_id"`
	EventType   string           `spanner:"event_type"`
	AggregateID string           `spanner:"aggregate_id"`
	Payload     spanner.NullJSON `spanner:"payload"`
	Status      string           `spanner:"status"`
	CreatedAt   time.Time        `spanner:"created_at"`
	ProcessedAt spanner.NullTime `spanner:"processed_at"`
}

func InsertMut(data *Data) *spanner.Mutation {
	return spanner.InsertMap(TableName, map[string]interface{}{
		EventID:     data.EventID,
		EventType:   data.EventType,
		AggregateID: data.AggregateID,
		Payload:     data.Payload,
		Status:      data.Status,
		CreatedAt:   data.CreatedAt,
		ProcessedAt: data.ProcessedAt,
	})
}
