package corporate

import (
	"context"

	"stocky/pkg/common"

	"github.com/jmoiron/sqlx"
)

func saveAction(ctx context.Context, tx *sqlx.Tx, request Request) error {
	result, err := tx.ExecContext(ctx, `
		INSERT INTO corporate_actions (event_key, type, symbol, new_symbol, ratio)
		VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5::numeric, 0))
		ON CONFLICT (event_key) DO NOTHING`,
		request.EventID, request.Type, request.Symbol, request.NewSymbol, request.Ratio)
	if err != nil {
		return err
	}

	saved, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if saved == 0 {
		return common.Conflict("corporate action is already applied")
	}
	return nil
}
