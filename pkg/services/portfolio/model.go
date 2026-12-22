package portfolio

import (
	"time"

	"github.com/shopspring/decimal"
)

type Holding struct {
	Symbol         string          `db:"symbol" json:"symbol"`
	Quantity       decimal.Decimal `db:"quantity" json:"quantity"`
	Price          decimal.Decimal `db:"price" json:"price"`
	PriceUpdatedAt time.Time       `db:"fetched_at" json:"priceUpdatedAt"`
	PriceStale     bool            `json:"priceStale"`
	Value          decimal.Decimal `json:"value"`
}

type Portfolio struct {
	UserID     string          `json:"userId"`
	Holdings   []Holding       `json:"holdings"`
	TotalValue decimal.Decimal `json:"totalValue"`
}

type ShareCount struct {
	Symbol   string          `db:"symbol" json:"symbol"`
	Quantity decimal.Decimal `db:"quantity" json:"quantity"`
}

type Stats struct {
	UserID       string          `json:"userId"`
	TodayShares  []ShareCount    `json:"todayShares"`
	CurrentValue decimal.Decimal `json:"currentValue"`
}

type DailyValue struct {
	Date  string          `db:"date" json:"date"`
	Value decimal.Decimal `db:"value" json:"value"`
}
