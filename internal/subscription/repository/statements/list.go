package statements

import (
	"context"

	"effective-test/internal/subscription/dto"
	"effective-test/pkg/postgres"
)

func List(ctx context.Context, db postgres.Querier, request dto.ListSubscriptions) (postgres.Rows, error) {
	const sql = `
		SELECT
			id
			, public_id
			, service_name
			, price
			, user_id
			, start_date
			, end_date
			, created_at
			, updated_at
		FROM subscriptions
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2
	`

	return db.Query(ctx, sql, request.Limit, request.Offset)
}
