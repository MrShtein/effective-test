package statements

import (
	"context"

	"effective-test/internal/subscription/entity"
	"effective-test/pkg/postgres"
)

func Create(ctx context.Context, db postgres.Querier, subscription entity.Subscription) postgres.Row {
	const sql = `
		INSERT INTO subscriptions
		(
			public_id
			, service_name
			, price
			, user_id
			, start_date
			, end_date
			, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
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
		subscription.CreatedAt,
	)
}
