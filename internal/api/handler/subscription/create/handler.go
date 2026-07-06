package create

import (
	"context"
	"net/http"

	"effective-test/internal/api/protocol"
	"effective-test/internal/subscription/dto"
	"effective-test/pkg/logger"
)

type Creator interface {
	Create(ctx context.Context, request dto.CreateSubscription) (dto.Subscription, error)
}

func New(c Creator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		logger.Info(ctx, "create subscription handler start")

		var request RequestDto
		if err := protocol.DecodeJSONFromRequestStrict(w, r, &request); err != nil {
			logger.Error(ctx, err)
			protocol.FailureResponse(ctx, w, protocol.MakeErrorArray(err))
			return
		}

		createRequest, validationErrors := request.ToDTO()
		if len(validationErrors) > 0 {
			logger.Errors(ctx, validationErrors)
			protocol.FailureResponse(ctx, w, validationErrors)
			return
		}

		subscription, err := c.Create(ctx, createRequest)
		if err != nil {
			logger.Error(ctx, err)
			protocol.FailureResponse(ctx, w, protocol.MakeErrorArray(err))
			return
		}

		protocol.ResponseCreated(ctx, w, subscription)
		logger.Info(ctx, "create subscription handler end")
	}
}
