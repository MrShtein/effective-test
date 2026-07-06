package update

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

type Updater interface {
	Update(ctx context.Context, id uuid.UUID, request dto.UpdateSubscription) (dto.Subscription, error)
}

func New(u Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		logger.Info(ctx, "update subscription handler start")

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

		var request RequestDto
		if err = protocol.DecodeJSONFromRequestStrict(w, r, &request); err != nil {
			logger.Error(ctx, err)
			protocol.FailureResponse(ctx, w, protocol.MakeErrorArray(err))
			return
		}

		updateRequest, validationErrors := request.ToDTO()
		if len(validationErrors) > 0 {
			logger.Errors(ctx, validationErrors)
			protocol.FailureResponse(ctx, w, validationErrors)
			return
		}

		subscription, err := u.Update(ctx, id, updateRequest)
		if err != nil {
			logger.Error(ctx, err)
			protocol.FailureResponse(ctx, w, protocol.MakeErrorArray(err))
			return
		}

		protocol.ResponseSuccess(ctx, w, subscription)
		logger.Info(ctx, "update subscription handler end")
	}
}
