package remove

import (
	"context"
	"net/http"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/api/protocol"
	"effective-test/pkg/errs"
	"effective-test/pkg/logger"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Remover interface {
	Delete(ctx context.Context, id uuid.UUID) error
}

func New(d Remover) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		logger.Info(ctx, "delete subscription handler start")

		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			logger.Error(ctx, err)
			protocol.FailureResponse(ctx, w, protocol.MakeErrorArray(apperrors.MakeValidationError(
				errs.InvalidSubscriptionIDErrCode,
				errs.InvalidSubscriptionIDErrMsg,
				"id",
			)))
			return
		}

		if err = d.Delete(ctx, id); err != nil {
			logger.Error(ctx, err)
			protocol.FailureResponse(ctx, w, protocol.MakeErrorArray(err))
			return
		}

		protocol.ResponseDeleted(w)
		logger.Info(ctx, "delete subscription handler end")
	}
}
