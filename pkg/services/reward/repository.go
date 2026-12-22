package reward

import (
	"context"
	"time"

	"stocky/pkg/services/stock"

	"github.com/jmoiron/sqlx"
)

const selectEvent = `
	SELECT id, event_key, user_id, type, symbol, quantity, unit_price, reverses_id, occurred_at
	FROM stock_events `

func findByKey(ctx context.Context, db sqlx.ExtContext, key string) (stock.Event, error) {
	var event stock.Event
	err := sqlx.GetContext(ctx, db, &event, selectEvent+`WHERE event_key = $1`, key)
	return event, err
}

func findByID(ctx context.Context, db sqlx.ExtContext, id int64) (stock.Event, error) {
	var event stock.Event
	err := sqlx.GetContext(ctx, db, &event, selectEvent+`WHERE id = $1 AND type = $2`, id, stock.EventReward)
	return event, err
}

func findSince(ctx context.Context, db sqlx.ExtContext, userID string, since time.Time) ([]stock.Event, error) {
	var events []stock.Event
	err := sqlx.SelectContext(ctx, db, &events, selectEvent+`
		WHERE user_id = $1
		  AND type = $2
		  AND occurred_at >= $3
		  AND id NOT IN (SELECT reverses_id FROM stock_events WHERE user_id = $1 AND reverses_id IS NOT NULL)
		ORDER BY occurred_at, id`, userID, stock.EventReward, since)
	return events, err
}

func wasSplitAfter(ctx context.Context, db sqlx.ExtContext, event stock.Event) (bool, error) {
	var split bool
	err := sqlx.GetContext(ctx, db, &split, `
		SELECT EXISTS (
			SELECT 1 FROM stock_events
			WHERE user_id = $1 AND symbol = $2 AND type = $3 AND id > $4
		)`, event.UserID, event.Symbol, stock.EventSplit, event.ID)
	return split, err
}
