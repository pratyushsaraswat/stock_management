package price

import (
	"context"
	"math/rand/v2"

	"stocky/pkg/common"

	"github.com/shopspring/decimal"
)

type Provider interface {
	FetchPrice(ctx context.Context, symbol string) (decimal.Decimal, error)
}

type RandomProvider struct{}

func NewRandomProvider() RandomProvider {
	return RandomProvider{}
}

func (RandomProvider) FetchPrice(context.Context, string) (decimal.Decimal, error) {
	const minPrice, maxPrice = 100.0, 5000.0
	price := minPrice + rand.Float64()*(maxPrice-minPrice)
	return decimal.NewFromFloat(price).Round(common.MoneyScale), nil
}
