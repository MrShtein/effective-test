package service

import (
	"context"

	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/entity"

	"github.com/google/uuid"
)

type repository interface {
	Create(ctx context.Context, subscription entity.Subscription) (entity.Subscription, error)
	Update(ctx context.Context, subscription entity.Subscription) (entity.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) (entity.Subscription, error)
	List(ctx context.Context, request dto.ListSubscriptions) ([]entity.Subscription, error)
	GetByTotalCostPeriod(ctx context.Context, request dto.CalculateTotalCost) ([]entity.Subscription, error)
	GetByPublicID(ctx context.Context, id uuid.UUID) (entity.Subscription, error)
	GetByUserIDAndServiceName(ctx context.Context, userID uuid.UUID, serviceName string) (entity.Subscription, error)
}

type Subscription struct {
	repo repository
}

func New(repo repository) *Subscription {
	return &Subscription{
		repo: repo,
	}
}
