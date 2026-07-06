package statements

import (
	"context"

	"effective-test/pkg/postgres"

	"github.com/google/uuid"
)

func Delete(ctx context.Context, db postgres.Querier, id uuid.UUID) postgres.Row {
	const sql = `
		DELETE FROM subscriptions
		WHERE public_id = $1
		RETURNING
			id
			, public_id
			, service_name
			, price
			, user_id
			, start_date
			, end_date
			, created_at
			, updated_at
	`

	return db.QueryRow(ctx, sql, id)
}
