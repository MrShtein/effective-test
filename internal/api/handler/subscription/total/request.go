package total

import (
	"net/url"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/entity"
	"effective-test/pkg/errs"
	"effective-test/pkg/validator"

	"github.com/google/uuid"
)

const maxServiceNameLength = 100

type RequestDto struct {
	StartDate   entity.Month
	EndDate     entity.Month
	UserID      *uuid.UUID
	ServiceName *string
}

func NewRequest(query url.Values) (RequestDto, []error) {
	var validationErrors []error

	startDate := parseStartDate(query.Get("start_date"), &validationErrors)
	endDate := parseEndDate(query.Get("end_date"), &validationErrors)
	validatePeriod(startDate, endDate, &validationErrors)
	userID := parseUserID(query.Get("user_id"), &validationErrors)
	serviceName := parseServiceName(query.Get("service_name"), &validationErrors)

	if len(validationErrors) > 0 {
		return RequestDto{}, validationErrors
	}

	return RequestDto{
		StartDate:   startDate,
		EndDate:     endDate,
		UserID:      userID,
		ServiceName: serviceName,
	}, nil
}

func (r RequestDto) ToDTO() dto.CalculateTotalCost {
	return dto.CalculateTotalCost{
		StartDate:   r.StartDate.Time(),
		EndDate:     r.EndDate.Time(),
		UserID:      r.UserID,
		ServiceName: r.ServiceName,
	}
}

func parseStartDate(raw string, validationErrors *[]error) entity.Month {
	if raw == "" {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.EmptySubscriptionStartDateErrCode,
			errs.EmptySubscriptionStartDateErrMsg,
			"start_date",
		))
		return entity.Month{}
	}

	startDate, err := entity.ParseMonth(raw)
	if err != nil {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionStartDateErrCode,
			errs.InvalidSubscriptionStartDateErrMsg,
			"start_date",
		))
		return entity.Month{}
	}

	return startDate
}

func parseEndDate(raw string, validationErrors *[]error) entity.Month {
	if raw == "" {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionEndDateErrCode,
			errs.InvalidSubscriptionEndDateErrMsg,
			"end_date",
		))
		return entity.Month{}
	}

	endDate, err := entity.ParseMonth(raw)
	if err != nil {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionEndDateErrCode,
			errs.InvalidSubscriptionEndDateErrMsg,
			"end_date",
		))
		return entity.Month{}
	}

	return endDate
}

func validatePeriod(startDate entity.Month, endDate entity.Month, validationErrors *[]error) {
	if startDate.Time().IsZero() || endDate.Time().IsZero() {
		return
	}

	if endDate.Before(startDate) {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionPeriodErrCode,
			errs.InvalidSubscriptionPeriodErrMsg,
			"end_date",
		))
	}
}

func parseUserID(raw string, validationErrors *[]error) *uuid.UUID {
	if raw == "" {
		return nil
	}

	userID, err := uuid.Parse(raw)
	if err != nil {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionUserIDErrCode,
			errs.InvalidSubscriptionUserIDErrMsg,
			"user_id",
		))
		return nil
	}

	return &userID
}

func parseServiceName(raw string, validationErrors *[]error) *string {
	if raw == "" {
		return nil
	}

	switch {
	case validator.IsBlankString(raw), validator.HasEdgeSpaces(raw):
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidServiceNameErrCode,
			errs.InvalidServiceNameErrMsg,
			"service_name",
		))
	case validator.IsLongerThan(raw, maxServiceNameLength):
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.TooLongServiceNameErrCode,
			errs.TooLongServiceNameErrMsg,
			"service_name",
		))
	}

	return &raw
}
