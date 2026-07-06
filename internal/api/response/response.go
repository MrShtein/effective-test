package response

import "effective-test/pkg/errs"

type ErrorResponse struct {
	Status    string    `json:"status"`
	Kind      errs.Kind `json:"kind"`
	Parameter string    `json:"parameter"`
	ErrorCode errs.Code `json:"error_code"`
	Message   string    `json:"error_message"`
}

func NewErrorResponse(
	status string,
	kind errs.Kind,
	parameter string,
	errCode errs.Code,
	message string,
) ErrorResponse {
	kindForClient := errs.Other
	if kind == errs.Validation {
		kindForClient = errs.Validation
	}

	return ErrorResponse{
		Status:    status,
		Kind:      kindForClient,
		Parameter: parameter,
		ErrorCode: errCode,
		Message:   message,
	}
}

type SuccessResponse struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
}
