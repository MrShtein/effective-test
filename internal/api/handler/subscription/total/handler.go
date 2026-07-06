package total

import (
	"context"
	"net/http"

	"effective-test/internal/api/protocol"
	"effective-test/internal/subscription/dto"
	"effective-test/pkg/logger"
)

type Calculator interface {
	CalculateTotalCost(ctx context.Context, request dto.CalculateTotalCost) (dto.TotalCost, error)
}

func New(c Calculator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		logger.Info(ctx, "calculate subscriptions total cost handler start")

		request, validationErrors := NewRequest(r.URL.Query())
		if len(validationErrors) > 0 {
			logger.Errors(ctx, validationErrors)
			protocol.FailureResponse(ctx, w, validationErrors)
			return
		}

		totalCost, err := c.CalculateTotalCost(ctx, request.ToDTO())
		if err != nil {
			logger.Error(ctx, err)
			protocol.FailureResponse(ctx, w, protocol.MakeErrorArray(err))
			return
		}

		protocol.ResponseSuccess(ctx, w, totalCost)
		logger.Info(ctx, "calculate subscriptions total cost handler end")
	}
}
