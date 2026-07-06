package statements

import (
	"context"

	"effective-test/internal/subscription/entity"
	"effective-test/pkg/postgres"
)

func Update(ctx context.Context, db postgres.Querier, subscription entity.Subscription) postgres.Row {
	const sql = `
		UPDATE subscriptions
		SET
			service_name = $2
			, price = $3
			, user_id = $4
			, start_date = $5
			, end_date = $6
			, updated_at = $7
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

	return db.QueryRow(
		ctx,
		sql,
		subscription.PublicID,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		subscription.UpdatedAt,
	)
}
