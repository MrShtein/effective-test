package request

import (
	"time"

	"effective-test/internal/api/apperrors"
	"effective-test/pkg/errs"
	"effective-test/pkg/validator"

	"github.com/google/uuid"
)

const (
	maxServiceNameLength = 100
	minPrice             = 1
	maxPrice             = 1_000_000
)

type ParsedFields struct {
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
}

func ParseFields(
	serviceName string,
	price int,
	userID UserID,
	startDate StartDate,
	endDate *EndDate,
) (ParsedFields, []error) {
	var validationErrors []error

	validateServiceName(serviceName, &validationErrors)
	validatePrice(price, &validationErrors)
	validateUserID(userID, &validationErrors)
	validateStartDate(startDate, &validationErrors)
	validatePeriod(startDate, endDate, &validationErrors)

	if len(validationErrors) > 0 {
		return ParsedFields{}, validationErrors
	}

	return ParsedFields{
		ServiceName: serviceName,
		Price:       price,
		UserID:      userID.UUID(),
		StartDate:   startDate.Month().Time(),
		EndDate:     monthToTimePointer(endDate),
	}, nil
}

func validateServiceName(serviceName string, validationErrors *[]error) {
	switch {
	case validator.IsEmptyString(serviceName) || validator.IsBlankString(serviceName):
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.EmptyServiceNameErrCode,
			errs.EmptyServiceNameErrMsg,
			"service_name",
		))
	case validator.HasEdgeSpaces(serviceName):
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidServiceNameErrCode,
			errs.InvalidServiceNameErrMsg,
			"service_name",
		))
	case validator.IsLongerThan(serviceName, maxServiceNameLength):
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.TooLongServiceNameErrCode,
			errs.TooLongServiceNameErrMsg,
			"service_name",
		))
	}
}

func validatePrice(price int, validationErrors *[]error) {
	if validator.IsSmallerThan(minPrice, price) || validator.IsBiggerThan(maxPrice, price) {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionPriceErrCode,
			errs.InvalidSubscriptionPriceErrMsg,
			"price",
		))
	}
}

func validateUserID(userID UserID, validationErrors *[]error) {
	if userID.UUID() == uuid.Nil {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionUserIDErrCode,
			errs.InvalidSubscriptionUserIDErrMsg,
			"user_id",
		))
	}
}

func validateStartDate(startDate StartDate, validationErrors *[]error) {
	if startDate.Month().Time().IsZero() {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.EmptySubscriptionStartDateErrCode,
			errs.EmptySubscriptionStartDateErrMsg,
			"start_date",
		))
	}
}

func validatePeriod(startDate StartDate, endDate *EndDate, validationErrors *[]error) {
	if endDate == nil {
		return
	}

	if endDate.Month().Before(startDate.Month()) {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidSubscriptionPeriodErrCode,
			errs.InvalidSubscriptionPeriodErrMsg,
			"end_date",
		))
	}
}

func monthToTimePointer(month *EndDate) *time.Time {
	if month == nil {
		return nil
	}

	return new(month.Month().Time())
}
