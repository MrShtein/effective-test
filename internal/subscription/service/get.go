package service

import (
	"context"
	"fmt"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/mapper"
	"effective-test/pkg/errs"

	"github.com/google/uuid"
)

func (s *Subscription) GetByID(ctx context.Context, id uuid.UUID) (dto.Subscription, error) {
	const op = "subscription.service.GetByID"

	subscription, err := s.repo.GetByPublicID(ctx, id)
	if err != nil {
		return dto.Subscription{}, fmt.Errorf("%s: %w with db error: %w", op, apperrors.MakeStandardDBError(), err)
	}

	if subscription.IsZero() {
		return dto.Subscription{}, apperrors.MakeError(
			errs.NotExist,
			errs.SubscriptionNotFoundErrCode,
			"id",
			errs.SubscriptionNotFoundErrMsg,
		)
	}

	return mapper.SubscriptionEntityToDto(subscription), nil
}
