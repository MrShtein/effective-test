package get_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/api/handler/subscription/get"
	"effective-test/internal/subscription/dto"
	"effective-test/pkg/errs"
	"effective-test/pkg/logger"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const getHTTPCode = http.StatusOK

func TestMain(m *testing.M) {
	logger.TestInit()
	os.Exit(m.Run())
}

type getterStub struct {
	result dto.Subscription
	err    error
	called bool
	input  uuid.UUID
}

func (s *getterStub) GetByID(_ context.Context, id uuid.UUID) (dto.Subscription, error) {
	s.called = true
	s.input = id
	return s.result, s.err
}

func TestHandlerSuccess(t *testing.T) {
	subscriptionID := uuid.New()
	userID := uuid.New()
	provider := &getterStub{
		result: dto.Subscription{
			PublicID:    subscriptionID,
			ServiceName: "Yandex Plus",
			Price:       400,
			UserID:      userID,
			StartDate:   "07-2025",
			EndDate:     nil,
		},
	}
	req := newRequestWithID(subscriptionID.String())
	rr := httptest.NewRecorder()

	get.New(provider).ServeHTTP(rr, req)

	if rr.Code != getHTTPCode {
		t.Fatalf("expected status %d, got %d", getHTTPCode, rr.Code)
	}
	if !provider.called {
		t.Fatal("expected provider to be called")
	}
	if provider.input != subscriptionID {
		t.Fatalf("expected id %s, got %s", subscriptionID, provider.input)
	}
}

func TestHandlerReturnsBadRequestForInvalidID(t *testing.T) {
	provider := &getterStub{}
	req := newRequestWithID("bad-subscription-id")
	rr := httptest.NewRecorder()

	get.New(provider).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}
	if provider.called {
		t.Fatal("expected provider not to be called")
	}
}

func TestHandlerReturnsNotFound(t *testing.T) {
	provider := &getterStub{
		err: apperrors.MakeError(
			errs.NotExist,
			errs.SubscriptionNotFoundErrCode,
			"id",
			errs.SubscriptionNotFoundErrMsg,
		),
	}
	req := newRequestWithID(uuid.NewString())
	rr := httptest.NewRecorder()

	get.New(provider).ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr.Code)
	}
}

func newRequestWithID(id string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/"+id, http.NoBody)
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id)

	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
}
