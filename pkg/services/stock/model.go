package stock

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	StatusActive   = "ACTIVE"
	StatusDelisted = "DELISTED"
	EventReward    = "REWARD"
	EventReversal  = "REVERSAL"
	EventSplit     = "SPLIT"
	EventMerger    = "MERGER"
)

type Event struct {
	ID         int64           `db:"id"`
	EventKey   *string         `db:"event_key"`
	UserID     string          `db:"user_id"`
	Type       string          `db:"type"`
	Symbol     string          `db:"symbol"`
	Quantity   decimal.Decimal `db:"quantity"`
	UnitPrice  decimal.Decimal `db:"unit_price"`
	ReversesID *int64          `db:"reverses_id"`
	OccurredAt time.Time       `db:"occurred_at"`
}

type Holder struct {
	UserID   string          `db:"user_id"`
	Quantity decimal.Decimal `db:"quantity"`
}
