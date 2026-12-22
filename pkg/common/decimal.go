package common

import "github.com/shopspring/decimal"

const (
	QuantityScale = 6
	MoneyScale    = 4
)

func IsValidDecimal(value, max decimal.Decimal) bool {
	if value.Exponent() < -QuantityScale || value.Exponent() > QuantityScale {
		return false
	}
	return value.IsPositive() && value.LessThanOrEqual(max)
}
