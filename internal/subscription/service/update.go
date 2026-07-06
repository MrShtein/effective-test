package service

import (
	"context"
	"fmt"
	"time"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/entity"
	"effective-test/internal/subscription/mapper"
	"effective-test/pkg/errs"

	"github.com/google/uuid"
)

func (s *Subscription) Update(ctx context.Context, id uuid.UUID, request dto.UpdateSubscription) (dto.Subscription, error) {
	const op = "subscription.service.Update"

	currentSubscription, err := s.repo.GetByPublicID(ctx, id)
	if err != nil {
		return dto.Subscription{}, fmt.Errorf("%s: %w with db error: %w", op, apperrors.MakeStandardDBError(), err)
	}

	if currentSubscription.IsZero() {
		return dto.Subscription{}, apperrors.MakeError(
			errs.NotExist,
			errs.SubscriptionNotFoundErrCode,
			"id",
			errs.SubscriptionNotFoundErrMsg,
		)
	}

	existingSubscription, err := s.repo.GetByUserIDAndServiceName(ctx, request.UserID, request.ServiceName)
	if err != nil {
		return dto.Subscription{}, fmt.Errorf("%s: %w with db error: %w", op, apperrors.MakeStandardDBError(), err)
	}

	if !existingSubscription.IsZero() && existingSubscription.PublicID != id {
		return dto.Subscription{}, apperrors.MakeError(
			errs.Exist,
			errs.SubscriptionAlreadyExistsErrCode,
			"service_name",
			errs.SubscriptionAlreadyExistsErrMsg,
		)
	}

	now := time.Now()
	subscription := entity.Subscription{
		ID:          currentSubscription.ID,
		PublicID:    id,
		ServiceName: request.ServiceName,
		Price:       request.Price,
		UserID:      request.UserID,
		StartDate:   request.StartDate,
		EndDate:     request.EndDate,
		CreatedAt:   currentSubscription.CreatedAt,
		UpdatedAt:   &now,
	}

	updatedSubscription, err := s.repo.Update(ctx, subscription)
	if err != nil {
		return dto.Subscription{}, fmt.Errorf("%s: %w with db error: %w", op, apperrors.MakeStandardDBError(), err)
	}

	return mapper.SubscriptionEntityToDto(updatedSubscription), nil
}
