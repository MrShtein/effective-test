package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"effective-test/internal/api/apperrors"
	"effective-test/pkg/errs"
)

const maxBodySize = 1024 * 1024

func DecodeJSONFromRequestStrict(w http.ResponseWriter, r *http.Request, dst any) error {
	ct := r.Header.Get("Content-Type")
	if ct != "" {
		mediaType := strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))
		if mediaType != "application/json" {
			return apperrors.MakeHeaderError()
		}
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)

	return DecodeJSON(r.Body, dst)
}

func DecodeJSON(src io.Reader, dst any) error {
	var buf bytes.Buffer
	tee := io.TeeReader(src, &buf)

	dec := json.NewDecoder(tee)
	dec.DisallowUnknownFields()

	err := dec.Decode(&dst)
	if err != nil {
		return makeError(err)
	}

	err = dec.Decode(&struct{}{})
	if !errors.Is(err, io.EOF) {
		return apperrors.MakeSingleJSONError()
	}

	return nil
}

func MakeErrorArray(err error) []error {
	var arr []error
	return append(arr, err)
}

func makeError(err error) error {
	var syntaxError *json.SyntaxError
	var unmarshalTypeError *json.UnmarshalTypeError
	var domainErr *errs.Error

	switch {
	case errors.As(err, &domainErr):
		return domainErr
	case errors.As(err, &syntaxError):
		return apperrors.MakeJSONSyntaxError(syntaxError.Offset)
	case errors.Is(err, io.ErrUnexpectedEOF):
		return apperrors.MakeBadlyFormedJSONError()
	case errors.As(err, &unmarshalTypeError):
		return apperrors.MakeUnmarshalTypeError(unmarshalTypeError.Field, unmarshalTypeError.Offset)
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return apperrors.MakeUnknownFieldError(err)
	case errors.Is(err, io.EOF):
		return apperrors.MakeEmptyBodyError()
	case err.Error() == "http: request body too large":
		return apperrors.MakeToLargeRequestError()
	default:
		msg := fmt.Sprintf(errs.UnknownFieldErrMsg, "json-body")
		return apperrors.MakeInvalidRequestError(errs.UnknownFieldErrCode, msg, "json-body")
	}
}
