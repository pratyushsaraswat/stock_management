package corporate

import (
	"context"
	"time"

	"stocky/pkg/common"
	"stocky/pkg/services/ledger"
	"stocky/pkg/services/price"
	"stocky/pkg/services/stock"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type action func(ctx context.Context, tx *sqlx.Tx, request Request) error

type Service struct {
	db      *sqlx.DB
	actions map[string]action
}

func NewService(db *sqlx.DB) *Service {
	return &Service{
		db: db,
		actions: map[string]action{
			ActionSplit:  split,
			ActionMerger: merge,
			ActionDelist: delist,
		},
	}
}

func (s *Service) Apply(ctx context.Context, request Request) error {
	if err := request.prepare(); err != nil {
		return err
	}
	apply, found := s.actions[request.Type]
	if !found {
		return common.BadRequest("unsupported corporate action: " + request.Type)
	}

	err := common.WithTransaction(ctx, s.db, func(tx *sqlx.Tx) error {
		if err := stock.LockForUpdate(ctx, tx, request.Symbol); err != nil {
			return err
		}
		if request.NewSymbol != "" {
			if err := stock.LockForUpdate(ctx, tx, request.NewSymbol); err != nil {
				return err
			}
		}
		if err := saveAction(ctx, tx, request); err != nil {
			return err
		}
		return apply(ctx, tx, request)
	})
	if err != nil {
		return err
	}

	logrus.WithFields(logrus.Fields{"type": request.Type, "symbol": request.Symbol}).Info("corporate action applied")
	return nil
}

func split(ctx context.Context, tx *sqlx.Tx, request Request) error {
	latest, err := price.Latest(ctx, tx, request.Symbol)
	if err != nil {
		return err
	}
	holders, err := stock.Holders(ctx, tx, request.Symbol)
	if err != nil {
		return err
	}

	newPrice := latest.Price.Div(request.Ratio).Round(common.MoneyScale)
	for _, holder := range holders {
		change := holder.Quantity.Mul(request.Ratio).Sub(holder.Quantity)
		if err := adjust(ctx, tx, stock.EventSplit, holder.UserID, request.Symbol, change, newPrice); err != nil {
			return err
		}
	}
	return price.Save(ctx, tx, request.Symbol, newPrice)
}

func merge(ctx context.Context, tx *sqlx.Tx, request Request) error {
	oldPrice, err := price.Latest(ctx, tx, request.Symbol)
	if err != nil {
		return err
	}
	newPrice, err := price.Latest(ctx, tx, request.NewSymbol)
	if err != nil {
		return err
	}
	holders, err := stock.Holders(ctx, tx, request.Symbol)
	if err != nil {
		return err
	}

	for _, holder := range holders {
		removed := holder.Quantity.Neg()
		if err := adjust(ctx, tx, stock.EventMerger, holder.UserID, request.Symbol, removed, oldPrice.Price); err != nil {
			return err
		}
		added := holder.Quantity.Mul(request.Ratio)
		if err := adjust(ctx, tx, stock.EventMerger, holder.UserID, request.NewSymbol, added, newPrice.Price); err != nil {
			return err
		}
	}
	return stock.Delist(ctx, tx, request.Symbol)
}

func delist(ctx context.Context, tx *sqlx.Tx, request Request) error {
	return stock.Delist(ctx, tx, request.Symbol)
}

func adjust(ctx context.Context, tx *sqlx.Tx, eventType, userID, symbol string, change, unitPrice decimal.Decimal) error {
	change = change.Round(common.QuantityScale)
	if change.IsZero() {
		return nil
	}

	event, err := stock.SaveEvent(ctx, tx, stock.Event{
		UserID:     userID,
		Type:       eventType,
		Symbol:     symbol,
		Quantity:   change,
		UnitPrice:  unitPrice,
		OccurredAt: time.Now(),
	})
	if err != nil {
		return err
	}
	return ledger.Save(ctx, tx, event.ID, ledger.StockTransfer(symbol, ledger.AccountMarket, ledger.AccountUserHoldings, change))
}
