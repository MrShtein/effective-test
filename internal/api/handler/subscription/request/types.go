package request

import (
	"encoding/json"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/subscription/entity"
	"effective-test/pkg/errs"

	"github.com/google/uuid"
)

type UserID uuid.UUID

func (u *UserID) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return apperrors.MakeValidationError(
			errs.InvalidSubscriptionUserIDErrCode,
			errs.InvalidSubscriptionUserIDErrMsg,
			"user_id",
		)
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return apperrors.MakeValidationError(
			errs.InvalidSubscriptionUserIDErrCode,
			errs.InvalidSubscriptionUserIDErrMsg,
			"user_id",
		)
	}

	*u = UserID(id)

	return nil
}

func (u UserID) UUID() uuid.UUID {
	return uuid.UUID(u)
}

type StartDate struct {
	month entity.Month
}

func (d *StartDate) UnmarshalJSON(data []byte) error {
	month, err := unmarshalMonth(data, errs.InvalidSubscriptionStartDateErrCode, errs.InvalidSubscriptionStartDateErrMsg, "start_date")
	if err != nil {
		return err
	}

	d.month = month

	return nil
}

func (d StartDate) Month() entity.Month {
	return d.month
}

type EndDate struct {
	month entity.Month
}

func (d *EndDate) UnmarshalJSON(data []byte) error {
	month, err := unmarshalMonth(data, errs.InvalidSubscriptionEndDateErrCode, errs.InvalidSubscriptionEndDateErrMsg, "end_date")
	if err != nil {
		return err
	}

	d.month = month

	return nil
}

func (d EndDate) Month() entity.Month {
	return d.month
}

func unmarshalMonth(data []byte, code errs.Code, msg string, parameter string) (entity.Month, error) {
	var month entity.Month
	if err := month.UnmarshalJSON(data); err != nil {
		return entity.Month{}, apperrors.MakeValidationError(code, msg, parameter)
	}

	return month, nil
}
