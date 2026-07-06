package list

import (
	"context"
	"net/http"

	"effective-test/internal/api/protocol"
	"effective-test/internal/subscription/dto"
	"effective-test/pkg/logger"
)

type Lister interface {
	List(ctx context.Context, request dto.ListSubscriptions) ([]dto.Subscription, error)
}

func New(l Lister) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		logger.Info(ctx, "list subscriptions handler start")

		request, validationErrors := NewRequest(r.URL.Query())
		if len(validationErrors) > 0 {
			logger.Errors(ctx, validationErrors)
			protocol.FailureResponse(ctx, w, validationErrors)
			return
		}

		subscriptions, err := l.List(ctx, request.ToDTO())
		if err != nil {
			logger.Error(ctx, err)
			protocol.FailureResponse(ctx, w, protocol.MakeErrorArray(err))
			return
		}

		protocol.ResponseSuccess(ctx, w, subscriptions)
		logger.Info(ctx, "list subscriptions handler end")
	}
}
