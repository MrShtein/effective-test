package apperrors

import (
	"fmt"
	"strings"

	"effective-test/pkg/errs"
)

const somethingWentWrongMsg = "Something went wrong"

func MakeError(kind errs.Kind, code errs.Code, parameter string, msg string) *errs.Error {
	return errs.New(kind, code, parameter, msg)
}

func MakeValidationError(code errs.Code, msg string, parameter string) *errs.Error {
	return errs.New(errs.Validation, code, parameter, msg)
}

func MakeInvalidRequestError(code errs.Code, msg string, parameter string) *errs.Error {
	return errs.New(errs.InvalidRequest, code, parameter, msg)
}

func MakeEntityAlreadyExistError(entityName string, code errs.Code, parameter string) *errs.Error {
	msg := entityName + " already exist"
	return errs.New(errs.Exist, code, parameter, msg)
}

func MakeEntityNotFoundError(entityName string, code errs.Code, parameter string) *errs.Error {
	msg := entityName + " not found"
	return errs.New(errs.NotExist, code, parameter, msg)
}

func MakeStandardDBError() *errs.Error {
	return errs.New(errs.Database, errs.UnknownErrCode, "", somethingWentWrongMsg)
}

func MakeStandardError(kind errs.Kind, code errs.Code) *errs.Error {
	return errs.New(kind, code, "", somethingWentWrongMsg)
}

func MakeHeaderError() *errs.Error {
	return errs.New(
		errs.InvalidRequest,
		errs.UnsupportedMediaTypeErrCode,
		"content-type",
		"Content-Type header is not application/json",
	)
}

func MakeJSONSyntaxError(offset int64) *errs.Error {
	msg := fmt.Sprintf("Request body contains badly-formed JSON (at position %d)", offset)
	return errs.New(errs.InvalidRequest, errs.JSONSyntaxErrCode, "json-body", msg)
}

func MakeBadlyFormedJSONError() *errs.Error {
	return errs.New(
		errs.InvalidRequest,
		errs.BadlyFormedJSONErrCode,
		"json-body",
		"Request body contains badly-formed JSON",
	)
}

func MakeUnmarshalTypeError(field string, offset int64) *errs.Error {
	msg := fmt.Sprintf("Request body contains an invalid value for the %q field (at position %d)", field, offset)
	return errs.New(errs.InvalidRequest, errs.UnmarshalTypeErrCode, field, msg)
}

func MakeUnknownFieldError(err error) *errs.Error {
	fieldName := strings.TrimPrefix(err.Error(), "json: unknown field ")
	msg := "Request body contains unknown field " + fieldName
	return errs.New(errs.InvalidRequest, errs.UnknownFieldErrCode, fieldName, msg)
}

func MakeEmptyBodyError() *errs.Error {
	return errs.New(
		errs.InvalidRequest,
		errs.EmptyBodyErrCode,
		"json-body",
		"Request body must not be empty",
	)
}

func MakeToLargeRequestError() *errs.Error {
	return errs.New(
		errs.TooLargeRequest,
		errs.TooLargeRequestErrCode,
		"",
		"Request body must not be larger than 1MB",
	)
}

func MakeSingleJSONError() *errs.Error {
	return errs.New(
		errs.InvalidRequest,
		errs.SingleJSONErrCode,
		"",
		"Request body must only contain a single JSON object",
	)
}
