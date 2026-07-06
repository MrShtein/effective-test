package service

import (
	"context"
	"fmt"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/entity"
	"effective-test/internal/subscription/mapper"
	"effective-test/pkg/errs"
)

func (s *Subscription) Create(ctx context.Context, request dto.CreateSubscription) (dto.Subscription, error) {
	const op = "subscription.service.Create"

	existingSubscription, err := s.repo.GetByUserIDAndServiceName(ctx, request.UserID, request.ServiceName)
	if err != nil {
		return dto.Subscription{}, fmt.Errorf("%s: %w with db error: %w", op, apperrors.MakeStandardDBError(), err)
	}

	if !existingSubscription.IsZero() {
		return dto.Subscription{}, apperrors.MakeError(
			errs.Exist,
			errs.SubscriptionAlreadyExistsErrCode,
			"service_name",
			errs.SubscriptionAlreadyExistsErrMsg,
		)
	}

	subscription := entity.NewSubscription(
		request.ServiceName,
		request.Price,
		request.UserID,
		request.StartDate,
		request.EndDate,
	)

	createdSubscription, err := s.repo.Create(ctx, subscription)
	if err != nil {
		return dto.Subscription{}, fmt.Errorf("%s: %w with db error: %w", op, apperrors.MakeStandardDBError(), err)
	}

	return mapper.SubscriptionEntityToDto(createdSubscription), nil
}
