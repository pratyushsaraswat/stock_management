package ledger

import (
	"context"

	"stocky/pkg/common"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

const (
	Debit  = "DEBIT"
	Credit = "CREDIT"

	AccountMarket        = "MARKET"
	AccountUserHoldings  = "USER_HOLDINGS"
	AccountCash          = "CASH"
	AccountRewardExpense = "REWARD_EXPENSE"
	AccountBrokerage     = "BROKERAGE"
	AccountExchange      = "EXCHANGE_CHARGES"
	AccountSEBI          = "SEBI_FEES"
	AccountSTT           = "STT"
	AccountStampDuty     = "STAMP_DUTY"
	AccountGST           = "GST"
)

type Entry struct {
	StockEventID int64           `db:"stock_event_id"`
	Account      string          `db:"account"`
	Direction    string          `db:"direction"`
	Symbol       *string         `db:"symbol"`
	Quantity     decimal.Decimal `db:"quantity"`
	Amount       decimal.Decimal `db:"amount"`
}

func TradeEntries(symbol string, quantity, price decimal.Decimal) []Entry {
	value := quantity.Mul(price).Round(common.MoneyScale)

	entries := StockTransfer(symbol, AccountMarket, AccountUserHoldings, quantity)
	entries = append(entries, CashTransfer(AccountCash, AccountRewardExpense, value)...)
	for _, fee := range CalculateFees(value.Abs()) {
		entries = append(entries, CashTransfer(AccountCash, fee.Account, fee.Amount)...)
	}
	return entries
}

func StockTransfer(symbol, from, to string, quantity decimal.Decimal) []Entry {
	return transfer(from, to, quantity, func(entry *Entry, value decimal.Decimal) {
		entry.Symbol = &symbol
		entry.Quantity = value
	})
}

func CashTransfer(from, to string, amount decimal.Decimal) []Entry {
	return transfer(from, to, amount, func(entry *Entry, value decimal.Decimal) {
		entry.Amount = value
	})
}

func transfer(from, to string, value decimal.Decimal, setValue func(*Entry, decimal.Decimal)) []Entry {
	if value.IsZero() {
		return nil
	}
	if value.IsNegative() {
		from, to = to, from
		value = value.Abs()
	}

	debit := Entry{Account: to, Direction: Debit}
	credit := Entry{Account: from, Direction: Credit}
	setValue(&debit, value)
	setValue(&credit, value)
	return []Entry{debit, credit}
}

func Save(ctx context.Context, tx *sqlx.Tx, stockEventID int64, entries []Entry) error {
	for i := range entries {
		entries[i].StockEventID = stockEventID
	}
	_, err := tx.NamedExecContext(ctx, `
		INSERT INTO ledger_entries (stock_event_id, account, direction, symbol, quantity, amount)
		VALUES (:stock_event_id, :account, :direction, :symbol, :quantity, :amount)`, entries)
	return err
}
