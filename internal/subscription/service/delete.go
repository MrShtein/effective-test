package service

import (
	"context"
	"fmt"

	"effective-test/internal/api/apperrors"
	"effective-test/pkg/errs"

	"github.com/google/uuid"
)

func (s *Subscription) Delete(ctx context.Context, id uuid.UUID) error {
	const op = "subscription.service.Delete"

	subscription, err := s.repo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("%s: %w with db error: %w", op, apperrors.MakeStandardDBError(), err)
	}

	if subscription.IsZero() {
		return apperrors.MakeError(
			errs.NotExist,
			errs.SubscriptionNotFoundErrCode,
			"id",
			errs.SubscriptionNotFoundErrMsg,
		)
	}

	return nil
}
