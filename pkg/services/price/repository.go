package price

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"stocky/pkg/common"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

type Price struct {
	Price     decimal.Decimal `db:"price"`
	FetchedAt time.Time       `db:"fetched_at"`
}

func Latest(ctx context.Context, db sqlx.ExtContext, symbol string) (Price, error) {
	var latest Price
	err := sqlx.GetContext(ctx, db, &latest, `
		SELECT price, fetched_at
		FROM stock_prices
		WHERE symbol = $1
		ORDER BY fetched_at DESC, id DESC
		LIMIT 1`, symbol)
	if errors.Is(err, sql.ErrNoRows) {
		return Price{}, common.Unavailable("price not available for " + symbol)
	}
	return latest, err
}

func Save(ctx context.Context, db sqlx.ExtContext, symbol string, price decimal.Decimal) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO stock_prices (symbol, price, fetched_at)
		VALUES ($1, $2, clock_timestamp())`, symbol, price)
	return err
}
