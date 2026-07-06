package service

import (
	"context"
	"fmt"
	"time"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/entity"
)

const monthsInYear = 12

func (s *Subscription) CalculateTotalCost(ctx context.Context, request dto.CalculateTotalCost) (dto.TotalCost, error) {
	const op = "subscription.service.CalculateTotalCost"

	subscriptions, err := s.repo.GetByTotalCostPeriod(ctx, request)
	if err != nil {
		return dto.TotalCost{}, fmt.Errorf("%s: %w with db error: %w", op, apperrors.MakeStandardDBError(), err)
	}

	return dto.TotalCost{
		TotalPrice: calculateTotalCost(subscriptions, request.StartDate, request.EndDate),
	}, nil
}

func calculateTotalCost(subscriptions []entity.Subscription, periodStart time.Time, periodEnd time.Time) int {
	totalPrice := 0
	for _, subscription := range subscriptions {
		totalPrice += calculateSubscriptionCost(subscription, periodStart, periodEnd)
	}

	return totalPrice
}

func calculateSubscriptionCost(subscription entity.Subscription, periodStart time.Time, periodEnd time.Time) int {
	startDate := maxDate(entity.NewMonth(subscription.StartDate).Time(), entity.NewMonth(periodStart).Time())
	endDate := entity.NewMonth(periodEnd).Time()
	if subscription.EndDate != nil {
		endDate = minDate(entity.NewMonth(*subscription.EndDate).Time(), endDate)
	}
	if endDate.Before(startDate) {
		return 0
	}

	return subscription.Price * countMonths(startDate, endDate)
}

func countMonths(startDate time.Time, endDate time.Time) int {
	return (endDate.Year()-startDate.Year())*monthsInYear + int(endDate.Month()-startDate.Month()) + 1
}

func maxDate(left time.Time, right time.Time) time.Time {
	if left.After(right) {
		return left
	}

	return right
}

func minDate(left time.Time, right time.Time) time.Time {
	if left.Before(right) {
		return left
	}

	return right
}
