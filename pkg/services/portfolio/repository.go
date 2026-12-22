package portfolio

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
)

func findHoldings(ctx context.Context, db sqlx.ExtContext, userID string) ([]Holding, error) {
	holdings := []Holding{}
	err := sqlx.SelectContext(ctx, db, &holdings, `
		SELECT h.symbol, h.quantity, p.price, p.fetched_at
		FROM (
			SELECT symbol, SUM(quantity) AS quantity
			FROM stock_events
			WHERE user_id = $1
			GROUP BY symbol
			HAVING SUM(quantity) > 0
		) h
		JOIN LATERAL (
			SELECT price, fetched_at
			FROM stock_prices
			WHERE symbol = h.symbol
			ORDER BY fetched_at DESC, id DESC
			LIMIT 1
		) p ON TRUE
		ORDER BY h.symbol`, userID)
	return holdings, err
}

func findSharesRewardedSince(ctx context.Context, db sqlx.ExtContext, userID string, since time.Time) ([]ShareCount, error) {
	shares := []ShareCount{}
	err := sqlx.SelectContext(ctx, db, &shares, `
		SELECT symbol, SUM(quantity) AS quantity
		FROM stock_events
		WHERE user_id = $1
		  AND type = 'REWARD'
		  AND occurred_at >= $2
		  AND id NOT IN (SELECT reverses_id FROM stock_events WHERE user_id = $1 AND reverses_id IS NOT NULL)
		GROUP BY symbol
		ORDER BY symbol`, userID, since)
	return shares, err
}

func findDailyValues(ctx context.Context, db sqlx.ExtContext, userID string, today string) ([]DailyValue, error) {
	values := []DailyValue{}
	err := sqlx.SelectContext(ctx, db, &values, `
		WITH events AS (
			SELECT symbol, quantity, unit_price, (occurred_at AT TIME ZONE 'Asia/Kolkata')::date AS day
			FROM stock_events
			WHERE user_id = $1
		),
		days AS (
			SELECT generate_series(MIN(day), $2::date - 1, INTERVAL '1 day')::date AS day
			FROM events
		)
		SELECT to_char(d.day, 'YYYY-MM-DD') AS date,
		       ROUND(SUM(e.quantity * COALESCE(p.price, e.unit_price)), 4) AS value
		FROM days d
		JOIN events e ON e.day <= d.day
		LEFT JOIN LATERAL (
			SELECT price
			FROM stock_prices
			WHERE symbol = e.symbol
			  AND fetched_at < (d.day + 1)::timestamp AT TIME ZONE 'Asia/Kolkata'
			ORDER BY fetched_at DESC, id DESC
			LIMIT 1
		) p ON TRUE
		GROUP BY d.day
		ORDER BY d.day`, userID, today)
	return values, err
}
