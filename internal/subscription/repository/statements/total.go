package statements

import (
	"context"

	"effective-test/internal/subscription/dto"
	"effective-test/pkg/postgres"
)

func GetByTotalCostPeriod(ctx context.Context, db postgres.Querier, request dto.CalculateTotalCost) (postgres.Rows, error) {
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
		WHERE start_date <= $2
		  AND (end_date IS NULL OR end_date >= $1)
		  AND ($3::UUID IS NULL OR user_id = $3)
		  AND ($4::TEXT IS NULL OR service_name = $4)
		ORDER BY created_at DESC, id DESC
	`

	return db.Query(
		ctx,
		sql,
		request.StartDate,
		request.EndDate,
		request.UserID,
		request.ServiceName,
	)
}
