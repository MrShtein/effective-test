package list

import (
	"net/url"
	"strconv"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/subscription/dto"
	"effective-test/pkg/errs"
)

const (
	defaultLimit  = 20
	defaultOffset = 0
	minLimit      = 1
	maxLimit      = 100
	minOffset     = 0
)

type RequestDto struct {
	Limit  int
	Offset int
}

func NewRequest(query url.Values) (RequestDto, []error) {
	var validationErrors []error

	limit := parseLimit(query.Get("limit"), &validationErrors)
	offset := parseOffset(query.Get("offset"), &validationErrors)

	if len(validationErrors) > 0 {
		return RequestDto{}, validationErrors
	}

	return RequestDto{
		Limit:  limit,
		Offset: offset,
	}, nil
}

func (r RequestDto) ToDTO() dto.ListSubscriptions {
	return dto.ListSubscriptions{
		Limit:  r.Limit,
		Offset: r.Offset,
	}
}

func parseLimit(raw string, validationErrors *[]error) int {
	if raw == "" {
		return defaultLimit
	}

	limit, err := strconv.Atoi(raw)
	if err != nil || limit < minLimit || limit > maxLimit {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidLimitErrCode,
			errs.InvalidLimitErrMsg,
			"limit",
		))
		return 0
	}

	return limit
}

func parseOffset(raw string, validationErrors *[]error) int {
	if raw == "" {
		return defaultOffset
	}

	offset, err := strconv.Atoi(raw)
	if err != nil || offset < minOffset {
		*validationErrors = append(*validationErrors, apperrors.MakeValidationError(
			errs.InvalidOffsetErrCode,
			errs.InvalidOffsetErrMsg,
			"offset",
		))
		return 0
	}

	return offset
}
