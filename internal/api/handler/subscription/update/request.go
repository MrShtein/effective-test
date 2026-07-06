package update

import (
	subscriptionrequest "effective-test/internal/api/handler/subscription/request"
	"effective-test/internal/subscription/dto"
)

type RequestDto struct {
	ServiceName string                        `json:"service_name"`
	Price       int                           `json:"price"`
	UserID      subscriptionrequest.UserID    `json:"user_id"`
	StartDate   subscriptionrequest.StartDate `json:"start_date"`
	EndDate     *subscriptionrequest.EndDate  `json:"end_date,omitempty"`
}

func (r *RequestDto) ToDTO() (dto.UpdateSubscription, []error) {
	fields, validationErrors := subscriptionrequest.ParseFields(
		r.ServiceName,
		r.Price,
		r.UserID,
		r.StartDate,
		r.EndDate,
	)
	if len(validationErrors) > 0 {
		return dto.UpdateSubscription{}, validationErrors
	}

	return dto.UpdateSubscription{
		ServiceName: fields.ServiceName,
		Price:       fields.Price,
		UserID:      fields.UserID,
		StartDate:   fields.StartDate,
		EndDate:     fields.EndDate,
	}, nil
}
