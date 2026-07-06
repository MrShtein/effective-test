package create

import (
	"effective-test/internal/api/apperrors"
	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/entity"
	"effective-test/pkg/errs"
	"effective-test/pkg/validator"
	"time"

	"github.com/google/uuid"
)

const (
	maxServiceNameLength = 100
	minPrice             = 1
	maxPrice             = 1_000_000
)

type RequestDto struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`

	userID     uuid.UUID
	startMonth entity.Month
	endMonth   *entity.Month
}

func (r *RequestDto) Validate() []error {
	var validationErrors []error

	r.validateServiceName(&validationErrors)
	r.validatePrice(&validationErrors)
	r.validateUserID(&validationErrors)
	r.validatePeriod(&validationErrors)

	return validationErrors
}

func (r *RequestDto) ToDTO() dto.CreateSubscription {
	var endDate *time.Time
	if r.endMonth != nil {
		endDate = new(r.endMonth.Time())
	}

	return dto.CreateSubscription{
		ServiceName: r.ServiceName,
		Price:       r.Price,
		UserID:      r.userID,
		StartDate:   r.startMonth.Time(),
		EndDate:     endDate,
	}
}

func (r *RequestDto) validateServiceName(validationErrors *[]error) {
	switch {
	case validator.IsEmptyString(r.ServiceName) || validator.IsBlankString(r.ServiceName):
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.EmptyServiceNameErrCode,
			errs.EmptyServiceNameErrMsg,
			"service_name",
		))
	case validator.HasEdgeSpaces(r.ServiceName):
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidServiceNameErrCode,
			errs.InvalidServiceNameErrMsg,
			"service_name",
		))
	case validator.IsLongerThan(r.ServiceName, maxServiceNameLength):
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.TooLongServiceNameErrCode,
			errs.TooLongServiceNameErrMsg,
			"service_name",
		))
	}
}

func (r *RequestDto) validatePrice(validationErrors *[]error) {
	if validator.IsSmallerThan(minPrice, r.Price) || validator.IsBiggerThan(maxPrice, r.Price) {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionPriceErrCode,
			errs.InvalidSubscriptionPriceErrMsg,
			"price",
		))
	}
}

func (r *RequestDto) validateUserID(validationErrors *[]error) {
	userID, err := uuid.Parse(r.UserID)
	if err != nil {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionUserIDErrCode,
			errs.InvalidSubscriptionUserIDErrMsg,
			"user_id",
		))
		return
	}

	r.userID = userID
}

func (r *RequestDto) validatePeriod(validationErrors *[]error) {
	if r.StartDate == "" {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.EmptySubscriptionStartDateErrCode,
			errs.EmptySubscriptionStartDateErrMsg,
			"start_date",
		))
		return
	}

	startMonth, err := entity.ParseMonth(r.StartDate)
	if err != nil {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionStartDateErrCode,
			errs.InvalidSubscriptionStartDateErrMsg,
			"start_date",
		))
		return
	}

	r.startMonth = startMonth

	if r.EndDate == nil {
		return
	}

	endMonth, err := entity.ParseMonth(*r.EndDate)
	if err != nil {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionEndDateErrCode,
			errs.InvalidSubscriptionEndDateErrMsg,
			"end_date",
		))
		return
	}

	if endMonth.Before(startMonth) {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionPeriodErrCode,
			errs.InvalidSubscriptionPeriodErrMsg,
			"end_date",
		))
		return
	}

	r.endMonth = new(endMonth)
}
