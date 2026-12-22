package corporate

import (
	"strings"

	"stocky/pkg/common"

	"github.com/shopspring/decimal"
)

const (
	ActionSplit  = "SPLIT"
	ActionMerger = "MERGER"
	ActionDelist = "DELIST"
)

var maxRatio = decimal.NewFromInt(1000)

type Request struct {
	EventID   string          `json:"eventId" binding:"required,max=100"`
	Type      string          `json:"type" binding:"required,oneof=SPLIT MERGER DELIST"`
	Symbol    string          `json:"symbol" binding:"required,max=20"`
	NewSymbol string          `json:"newSymbol" binding:"required_if=Type MERGER,max=20"`
	Ratio     decimal.Decimal `json:"ratio"`
}

func (r *Request) prepare() error {
	r.Symbol = strings.ToUpper(strings.TrimSpace(r.Symbol))
	r.NewSymbol = strings.ToUpper(strings.TrimSpace(r.NewSymbol))

	if r.Type == ActionDelist {
		r.NewSymbol, r.Ratio = "", decimal.Zero
		return nil
	}
	if !common.IsValidDecimal(r.Ratio, maxRatio) {
		return common.BadRequest("ratio must be between 0.000001 and 1000 with at most 6 decimals")
	}
	if r.Type == ActionSplit {
		r.NewSymbol = ""
	}
	if r.Symbol == r.NewSymbol {
		return common.BadRequest("newSymbol must be different from symbol")
	}
	return nil
}
