package reward

import (
	"strings"
	"time"

	"stocky/pkg/common"
	"stocky/pkg/services/stock"

	"github.com/shopspring/decimal"
)

var maxQuantity = decimal.NewFromInt(1_000_000)

type CreateRequest struct {
	EventID    string          `json:"eventId" binding:"required,max=100"`
	UserID     string          `json:"userId" binding:"required,max=100"`
	Symbol     string          `json:"symbol" binding:"required,max=20"`
	Quantity   decimal.Decimal `json:"quantity"`
	RewardedAt time.Time       `json:"rewardedAt"`
}

func (r *CreateRequest) prepare() error {
	r.Symbol = strings.ToUpper(strings.TrimSpace(r.Symbol))

	if !common.IsValidDecimal(r.Quantity, maxQuantity) {
		return common.BadRequest("quantity must be between 0.000001 and 1000000 with at most 6 decimals")
	}
	if r.RewardedAt.IsZero() {
		r.RewardedAt = time.Now()
	}
	if r.RewardedAt.After(time.Now()) {
		return common.BadRequest("rewardedAt cannot be in the future")
	}
	return nil
}

func (r *CreateRequest) matches(event stock.Event) bool {
	return r.UserID == event.UserID && r.Symbol == event.Symbol && r.Quantity.Equal(event.Quantity)
}

type Reward struct {
	ID         int64           `json:"id"`
	UserID     string          `json:"userId"`
	Symbol     string          `json:"symbol"`
	Quantity   decimal.Decimal `json:"quantity"`
	RewardedAt time.Time       `json:"rewardedAt"`
}

func toReward(event stock.Event) Reward {
	return Reward{
		ID:         event.ID,
		UserID:     event.UserID,
		Symbol:     event.Symbol,
		Quantity:   event.Quantity,
		RewardedAt: event.OccurredAt.In(common.IST),
	}
}
