package stock

import (
	"context"
	"database/sql"
	"errors"

	"stocky/pkg/common"

	"github.com/jmoiron/sqlx"
)

var ErrDuplicateEvent = errors.New("duplicate stock event")

func LockForTrade(ctx context.Context, tx *sqlx.Tx, symbol string) error {
	return lockActive(ctx, tx, `SELECT status FROM stocks WHERE symbol = $1 FOR SHARE`, symbol)
}

func LockForUpdate(ctx context.Context, tx *sqlx.Tx, symbol string) error {
	return lockActive(ctx, tx, `SELECT status FROM stocks WHERE symbol = $1 FOR NO KEY UPDATE`, symbol)
}

func lockActive(ctx context.Context, tx *sqlx.Tx, query, symbol string) error {
	var status string
	err := tx.GetContext(ctx, &status, query, symbol)
	if errors.Is(err, sql.ErrNoRows) {
		return common.NotFound("stock not found: " + symbol)
	}
	if err != nil {
		return err
	}
	if status != StatusActive {
		return common.Conflict("stock is delisted: " + symbol)
	}
	return nil
}

func Exists(ctx context.Context, db sqlx.ExtContext, symbol string) (bool, error) {
	var exists bool
	err := sqlx.GetContext(ctx, db, &exists, `SELECT EXISTS (SELECT 1 FROM stocks WHERE symbol = $1)`, symbol)
	return exists, err
}

func ActiveSymbols(ctx context.Context, db sqlx.ExtContext) ([]string, error) {
	var symbols []string
	err := sqlx.SelectContext(ctx, db, &symbols, `SELECT symbol FROM stocks WHERE status = $1 ORDER BY symbol`, StatusActive)
	return symbols, err
}

func Delist(ctx context.Context, tx *sqlx.Tx, symbol string) error {
	_, err := tx.ExecContext(ctx, `UPDATE stocks SET status = $1 WHERE symbol = $2`, StatusDelisted, symbol)
	return err
}

func Holders(ctx context.Context, tx *sqlx.Tx, symbol string) ([]Holder, error) {
	var holders []Holder
	err := tx.SelectContext(ctx, &holders, `
		SELECT user_id, SUM(quantity) AS quantity
		FROM stock_events
		WHERE symbol = $1
		GROUP BY user_id
		HAVING SUM(quantity) > 0`, symbol)
	return holders, err
}

func SaveEvent(ctx context.Context, tx *sqlx.Tx, event Event) (Event, error) {
	err := tx.GetContext(ctx, &event.ID, `
		INSERT INTO stock_events (event_key, user_id, type, symbol, quantity, unit_price, reverses_id, occurred_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT DO NOTHING
		RETURNING id`,
		event.EventKey, event.UserID, event.Type, event.Symbol,
		event.Quantity, event.UnitPrice, event.ReversesID, event.OccurredAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Event{}, ErrDuplicateEvent
	}
	return event, err
}
