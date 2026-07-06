package statements

import (
	"context"

	"effective-test/pkg/postgres"

	"github.com/google/uuid"
)

func GetByUserIDAndServiceName(
	ctx context.Context,
	db postgres.Querier,
	userID uuid.UUID,
	serviceName string,
) postgres.Row {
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
		WHERE user_id = $1
		  AND service_name = $2
	`

	return db.QueryRow(ctx, sql, userID, serviceName)
}
