package ledger

import (
	"stocky/pkg/common"

	"github.com/shopspring/decimal"
)

type Fee struct {
	Account string
	Amount  decimal.Decimal
}

var (
	brokerageRate = decimal.RequireFromString("0.0003")
	exchangeRate  = decimal.RequireFromString("0.0000297")
	sebiRate      = decimal.RequireFromString("0.000001")
	sttRate       = decimal.RequireFromString("0.001")
	stampDutyRate = decimal.RequireFromString("0.00015")
	gstRate       = decimal.RequireFromString("0.18")
)

func CalculateFees(tradeValue decimal.Decimal) []Fee {
	brokerage := tradeValue.Mul(brokerageRate).Round(common.MoneyScale)
	exchange := tradeValue.Mul(exchangeRate).Round(common.MoneyScale)
	sebi := tradeValue.Mul(sebiRate).Round(common.MoneyScale)
	stt := tradeValue.Mul(sttRate).Round(common.MoneyScale)
	stampDuty := tradeValue.Mul(stampDutyRate).Round(common.MoneyScale)
	gst := decimal.Sum(brokerage, exchange, sebi).Mul(gstRate).Round(common.MoneyScale)

	return []Fee{
		{Account: AccountBrokerage, Amount: brokerage},
		{Account: AccountExchange, Amount: exchange},
		{Account: AccountSEBI, Amount: sebi},
		{Account: AccountSTT, Amount: stt},
		{Account: AccountStampDuty, Amount: stampDuty},
		{Account: AccountGST, Amount: gst},
	}
}
