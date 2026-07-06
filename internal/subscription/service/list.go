package service

import (
	"context"
	"fmt"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/mapper"
)

func (s *Subscription) List(ctx context.Context, request dto.ListSubscriptions) ([]dto.Subscription, error) {
	const op = "subscription.service.List"

	subscriptions, err := s.repo.List(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("%s: %w with db error: %w", op, apperrors.MakeStandardDBError(), err)
	}

	result := make([]dto.Subscription, 0, len(subscriptions))
	for _, subscription := range subscriptions {
		result = append(result, mapper.SubscriptionEntityToDto(subscription))
	}

	return result, nil
}
