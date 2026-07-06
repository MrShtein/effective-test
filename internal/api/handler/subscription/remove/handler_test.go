package remove_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/api/handler/subscription/remove"
	"effective-test/pkg/errs"
	"effective-test/pkg/logger"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const deletedHTTPCode = http.StatusNoContent

func TestMain(m *testing.M) {
	logger.TestInit()
	os.Exit(m.Run())
}

type removerStub struct {
	err    error
	called bool
	input  uuid.UUID
}

func (s *removerStub) Delete(_ context.Context, id uuid.UUID) error {
	s.called = true
	s.input = id
	return s.err
}

func TestHandlerSuccess(t *testing.T) {
	subscriptionID := uuid.New()
	provider := &removerStub{}
	req := newRequestWithID(subscriptionID.String())
	rr := httptest.NewRecorder()

	remove.New(provider).ServeHTTP(rr, req)

	if rr.Code != deletedHTTPCode {
		t.Fatalf("expected status %d, got %d", deletedHTTPCode, rr.Code)
	}
	if !provider.called {
		t.Fatal("expected provider to be called")
	}
	if provider.input != subscriptionID {
		t.Fatalf("expected id %s, got %s", subscriptionID, provider.input)
	}
}

func TestHandlerReturnsBadRequestForInvalidID(t *testing.T) {
	provider := &removerStub{}
	req := newRequestWithID("bad-subscription-id")
	rr := httptest.NewRecorder()

	remove.New(provider).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}
	if provider.called {
		t.Fatal("expected provider not to be called")
	}
}

func TestHandlerReturnsNotFound(t *testing.T) {
	provider := &removerStub{
		err: apperrors.MakeError(
			errs.NotExist,
			errs.SubscriptionNotFoundErrCode,
			"id",
			errs.SubscriptionNotFoundErrMsg,
		),
	}
	req := newRequestWithID(uuid.NewString())
	rr := httptest.NewRecorder()

	remove.New(provider).ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr.Code)
	}
}

func newRequestWithID(id string) *http.Request {
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/subscriptions/"+id, http.NoBody)
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id)

	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
}
