package mapper

import (
	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/entity"
	"effective-test/internal/subscription/repository/dbmodel"
	"effective-test/pkg/converter"
)

func SubscriptionEntityToDto(subscription entity.Subscription) dto.Subscription {
	var endDate *string
	if subscription.EndDate != nil {
		endDate = new(entity.NewMonth(*subscription.EndDate).String())
	}

	return dto.Subscription{
		PublicID:    subscription.PublicID,
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		UserID:      subscription.UserID,
		StartDate:   entity.NewMonth(subscription.StartDate).String(),
		EndDate:     endDate,
		CreatedAt:   subscription.CreatedAt,
		UpdatedAt:   subscription.UpdatedAt,
	}
}

func SubscriptionDBModelToEntity(subscriptionModel dbmodel.Subscription) entity.Subscription {
	return entity.Subscription{
		ID:          converter.IntFromNullInt64(subscriptionModel.ID),
		PublicID:    subscriptionModel.PublicID,
		ServiceName: converter.StringFromNullString(subscriptionModel.ServiceName),
		Price:       converter.IntFromNullInt64(subscriptionModel.Price),
		UserID:      subscriptionModel.UserID,
		StartDate:   converter.TimeFromNullTime(subscriptionModel.StartDate),
		EndDate:     converter.TimePointerFromNullTime(subscriptionModel.EndDate),
		CreatedAt:   converter.TimeFromNullTime(subscriptionModel.CreatedAt),
		UpdatedAt:   converter.TimePointerFromNullTime(subscriptionModel.UpdatedAt),
	}
}
