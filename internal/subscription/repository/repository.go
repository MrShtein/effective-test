package repository

import (
	"context"
	"errors"
	"fmt"

	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/entity"
	"effective-test/internal/subscription/mapper"
	"effective-test/internal/subscription/repository/dbmodel"
	"effective-test/internal/subscription/repository/statements"
	"effective-test/pkg/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Subscription struct {
	DB *postgres.DB
}

func New(db *postgres.DB) *Subscription {
	return &Subscription{DB: db}
}

func (r *Subscription) Create(ctx context.Context, subscription entity.Subscription) (entity.Subscription, error) {
	const op = "subscription.repository.Create"

	row := statements.Create(ctx, r.DB, subscription)
	subscriptionModel, err := r.parseSubscriptionRow(row, op)
	if err != nil {
		return entity.Subscription{}, err
	}

	return mapper.SubscriptionDBModelToEntity(subscriptionModel), nil
}

func (r *Subscription) Update(ctx context.Context, subscription entity.Subscription) (entity.Subscription, error) {
	const op = "subscription.repository.Update"

	row := statements.Update(ctx, r.DB, subscription)
	subscriptionModel, err := r.parseSubscriptionRow(row, op)
	if err != nil {
		return entity.Subscription{}, err
	}

	return mapper.SubscriptionDBModelToEntity(subscriptionModel), nil
}

func (r *Subscription) Delete(ctx context.Context, id uuid.UUID) (entity.Subscription, error) {
	const op = "subscription.repository.Delete"

	row := statements.Delete(ctx, r.DB, id)
	subscriptionModel, err := r.parseSubscriptionRow(row, op)
	if err != nil {
		return entity.Subscription{}, err
	}

	return mapper.SubscriptionDBModelToEntity(subscriptionModel), nil
}

func (r *Subscription) List(ctx context.Context, request dto.ListSubscriptions) ([]entity.Subscription, error) {
	const op = "subscription.repository.List"

	rows, err := statements.List(ctx, r.DB, request)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	return r.scanSubscriptions(rows, op)
}

func (r *Subscription) GetByTotalCostPeriod(ctx context.Context, request dto.CalculateTotalCost) ([]entity.Subscription, error) {
	const op = "subscription.repository.GetByTotalCostPeriod"

	rows, err := statements.GetByTotalCostPeriod(ctx, r.DB, request)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	return r.scanSubscriptions(rows, op)
}

func (r *Subscription) GetByPublicID(ctx context.Context, id uuid.UUID) (entity.Subscription, error) {
	const op = "subscription.repository.GetByPublicID"

	row := statements.GetByPublicID(ctx, r.DB, id)
	subscriptionModel, err := r.parseSubscriptionRow(row, op)
	if err != nil {
		return entity.Subscription{}, err
	}

	return mapper.SubscriptionDBModelToEntity(subscriptionModel), nil
}

func (r *Subscription) GetByUserIDAndServiceName(
	ctx context.Context,
	userID uuid.UUID,
	serviceName string,
) (entity.Subscription, error) {
	const op = "subscription.repository.GetByUserIDAndServiceName"

	row := statements.GetByUserIDAndServiceName(ctx, r.DB, userID, serviceName)
	subscriptionModel, err := r.parseSubscriptionRow(row, op)
	if err != nil {
		return entity.Subscription{}, err
	}

	return mapper.SubscriptionDBModelToEntity(subscriptionModel), nil
}

func (r *Subscription) parseSubscriptionRow(row postgres.Row, op string) (dbmodel.Subscription, error) {
	var foundSubscription dbmodel.Subscription
	if err := scanSubscription(row, &foundSubscription); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return dbmodel.Subscription{}, nil
		}

		return dbmodel.Subscription{}, fmt.Errorf("%s: %w", op, err)
	}

	return foundSubscription, nil
}

func (r *Subscription) scanSubscription(row postgres.Row) (dbmodel.Subscription, error) {
	var foundSubscription dbmodel.Subscription
	if err := scanSubscription(row, &foundSubscription); err != nil {
		return dbmodel.Subscription{}, err
	}

	return foundSubscription, nil
}

func (r *Subscription) scanSubscriptions(rows postgres.Rows, op string) ([]entity.Subscription, error) {
	subscriptions := make([]entity.Subscription, 0)
	for rows.Next() {
		subscriptionModel, err := r.scanSubscription(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		subscriptions = append(subscriptions, mapper.SubscriptionDBModelToEntity(subscriptionModel))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return subscriptions, nil
}

func scanSubscription(row postgres.Row, subscription *dbmodel.Subscription) error {
	return row.Scan(
		&subscription.ID,
		&subscription.PublicID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.StartDate,
		&subscription.EndDate,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)
}
