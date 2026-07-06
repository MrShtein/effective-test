package get

import (
	"context"
	"net/http"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/api/protocol"
	"effective-test/internal/subscription/dto"
	"effective-test/pkg/errs"
	"effective-test/pkg/logger"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Getter interface {
	GetByID(ctx context.Context, id uuid.UUID) (dto.Subscription, error)
}

func New(g Getter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		logger.Info(ctx, "get subscription handler start")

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

		subscription, err := g.GetByID(ctx, id)
		if err != nil {
			logger.Error(ctx, err)
			protocol.FailureResponse(ctx, w, protocol.MakeErrorArray(err))
			return
		}

		protocol.ResponseSuccess(ctx, w, subscription)
		logger.Info(ctx, "get subscription handler end")
	}
}
