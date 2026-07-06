package protocol

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"effective-test/internal/api/response"
	"effective-test/pkg/errs"
	"effective-test/pkg/logger"
)

const (
	successStatus       = "success"
	errorStatus         = "fail"
	unknownErrorMessage = "something went wrong"
)

func Response(ctx context.Context, w http.ResponseWriter, status int, data any) {
	out, err := json.Marshal(data)
	if err != nil {
		logger.Error(ctx, err)
		FailureResponse(ctx, w, nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err = w.Write(out); err != nil {
		logger.Error(ctx, err)
	}
}

func ResponseSuccess(ctx context.Context, w http.ResponseWriter, data any) {
	if data == nil {
		data = ""
	}

	Response(ctx, w, http.StatusOK, response.SuccessResponse{
		Status: successStatus,
		Data:   data,
	})
}

func ResponseCreated(ctx context.Context, w http.ResponseWriter, data any) {
	Response(ctx, w, http.StatusCreated, response.SuccessResponse{
		Status: successStatus,
		Data:   data,
	})
}

func ResponseDeleted(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func FailureResponse(ctx context.Context, w http.ResponseWriter, errList []error) {
	if len(errList) == 0 || errList[0] == nil {
		resp := response.NewErrorResponse(errorStatus, errs.Other, "", errs.UnknownErrCode, unknownErrorMessage)
		Response(ctx, w, http.StatusInternalServerError, resp)
		return
	}

	var domainErr *errs.Error
	if errors.As(errList[0], &domainErr) {
		httpCode := toHTTPCode(domainErr.Kind())
		errMsg := domainErr.Error()
		if httpCode == http.StatusInternalServerError {
			errMsg = unknownErrorMessage
		}

		resp := response.NewErrorResponse(
			errorStatus,
			domainErr.Kind(),
			domainErr.Parameter(),
			domainErr.Code(),
			errMsg,
		)
		Response(ctx, w, httpCode, resp)
		return
	}

	resp := response.NewErrorResponse(errorStatus, errs.Other, "", errs.UnknownErrCode, unknownErrorMessage)
	Response(ctx, w, http.StatusInternalServerError, resp)
}

func toHTTPCode(kind errs.Kind) int {
	switch kind {
	case errs.Other, errs.Invalid:
		return http.StatusInternalServerError
	case errs.Validation, errs.InvalidRequest:
		return http.StatusBadRequest
	case errs.NotExist:
		return http.StatusNotFound
	case errs.Exist:
		return http.StatusConflict
	case errs.TooLargeRequest:
		return http.StatusRequestEntityTooLarge
	case errs.Database, errs.IO, errs.Unanticipated:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}
