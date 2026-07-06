package repository

import (
	"context"
	"errors"
	"fmt"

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
	if err := row.Scan(
		&foundSubscription.ID,
		&foundSubscription.PublicID,
		&foundSubscription.ServiceName,
		&foundSubscription.Price,
		&foundSubscription.UserID,
		&foundSubscription.StartDate,
		&foundSubscription.EndDate,
		&foundSubscription.CreatedAt,
		&foundSubscription.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return dbmodel.Subscription{}, nil
		}

		return dbmodel.Subscription{}, fmt.Errorf("%s: %w", op, err)
	}

	return foundSubscription, nil
}
