package update_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/api/handler/subscription/update"
	"effective-test/internal/subscription/dto"
	"effective-test/pkg/errs"
	"effective-test/pkg/logger"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	updateHTTPCode  = http.StatusOK
	updateTestPrice = 400
)

func TestMain(m *testing.M) {
	logger.TestInit()
	os.Exit(m.Run())
}

type updaterStub struct {
	result dto.Subscription
	err    error
	called bool
	id     uuid.UUID
	input  dto.UpdateSubscription
}

func (s *updaterStub) Update(_ context.Context, id uuid.UUID, input dto.UpdateSubscription) (dto.Subscription, error) {
	s.called = true
	s.id = id
	s.input = input

	return s.result, s.err
}

func TestHandlerSuccess(t *testing.T) {
	subscriptionID := uuid.New()
	userID := uuid.New()
	provider := &updaterStub{
		result: dto.Subscription{
			PublicID:    subscriptionID,
			ServiceName: "Yandex Plus",
			Price:       updateTestPrice,
			UserID:      userID,
			StartDate:   "07-2025",
			EndDate:     nil,
		},
	}
	req := newJSONRequestWithID(t, subscriptionID.String(), map[string]any{
		"service_name": "Yandex Plus",
		"price":        updateTestPrice,
		"user_id":      userID.String(),
		"start_date":   "07-2025",
	})
	rr := httptest.NewRecorder()

	update.New(provider).ServeHTTP(rr, req)

	if rr.Code != updateHTTPCode {
		t.Fatalf("expected status %d, got %d", updateHTTPCode, rr.Code)
	}
	if !provider.called {
		t.Fatal("expected provider to be called")
	}
	if provider.id != subscriptionID {
		t.Fatalf("expected id %s, got %s", subscriptionID, provider.id)
	}
	if provider.input.ServiceName != "Yandex Plus" {
		t.Fatalf("expected service_name to be passed, got %s", provider.input.ServiceName)
	}
	if provider.input.Price != updateTestPrice {
		t.Fatalf("expected price to be passed, got %d", provider.input.Price)
	}
	if provider.input.UserID != userID {
		t.Fatalf("expected user_id to be passed, got %s", provider.input.UserID)
	}
}

func TestHandlerReturnsBadRequestForInvalidID(t *testing.T) {
	provider := &updaterStub{}
	req := newJSONRequestWithID(t, "bad-subscription-id", validUpdateBody(uuid.New()))
	rr := httptest.NewRecorder()

	update.New(provider).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}
	if provider.called {
		t.Fatal("expected provider not to be called")
	}
}

func TestHandlerValidationErrorDoesNotCallProvider(t *testing.T) {
	provider := &updaterStub{}
	req := newJSONRequestWithID(t, uuid.NewString(), map[string]any{
		"service_name": " Yandex Plus",
		"price":        updateTestPrice,
		"user_id":      uuid.NewString(),
		"start_date":   "07-2025",
	})
	rr := httptest.NewRecorder()

	update.New(provider).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}
	if provider.called {
		t.Fatal("expected provider not to be called")
	}
}

func TestHandlerReturnsBadRequestForInvalidJSON(t *testing.T) {
	provider := &updaterStub{}
	req := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/"+uuid.NewString(), bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	req = withRouteID(req, uuid.NewString())
	rr := httptest.NewRecorder()

	update.New(provider).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}
	if provider.called {
		t.Fatal("expected provider not to be called")
	}
}

func TestHandlerReturnsBadRequestForInvalidTypedFields(t *testing.T) {
	tests := []struct {
		name string
		body map[string]any
	}{
		{
			name: "invalid user id",
			body: map[string]any{
				"service_name": "Yandex Plus",
				"price":        updateTestPrice,
				"user_id":      "bad-user-id",
				"start_date":   "07-2025",
			},
		},
		{
			name: "invalid start date",
			body: map[string]any{
				"service_name": "Yandex Plus",
				"price":        updateTestPrice,
				"user_id":      uuid.NewString(),
				"start_date":   "7-2025",
			},
		},
		{
			name: "invalid end date",
			body: map[string]any{
				"service_name": "Yandex Plus",
				"price":        updateTestPrice,
				"user_id":      uuid.NewString(),
				"start_date":   "07-2025",
				"end_date":     "13-2025",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &updaterStub{}
			req := newJSONRequestWithID(t, uuid.NewString(), tt.body)
			rr := httptest.NewRecorder()

			update.New(provider).ServeHTTP(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", rr.Code)
			}
			if provider.called {
				t.Fatal("expected provider not to be called")
			}
		})
	}
}

func TestHandlerReturnsNotFound(t *testing.T) {
	provider := &updaterStub{
		err: apperrors.MakeError(
			errs.NotExist,
			errs.SubscriptionNotFoundErrCode,
			"id",
			errs.SubscriptionNotFoundErrMsg,
		),
	}
	req := newJSONRequestWithID(t, uuid.NewString(), validUpdateBody(uuid.New()))
	rr := httptest.NewRecorder()

	update.New(provider).ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr.Code)
	}
}

func TestHandlerReturnsConflictForDuplicate(t *testing.T) {
	provider := &updaterStub{
		err: apperrors.MakeError(
			errs.Exist,
			errs.SubscriptionAlreadyExistsErrCode,
			"service_name",
			errs.SubscriptionAlreadyExistsErrMsg,
		),
	}
	req := newJSONRequestWithID(t, uuid.NewString(), validUpdateBody(uuid.New()))
	rr := httptest.NewRecorder()

	update.New(provider).ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", rr.Code)
	}
}

func validUpdateBody(userID uuid.UUID) map[string]any {
	return map[string]any{
		"service_name": "Yandex Plus",
		"price":        updateTestPrice,
		"user_id":      userID.String(),
		"start_date":   "07-2025",
	}
}

func newJSONRequestWithID(t *testing.T, id string, body map[string]any) *http.Request {
	t.Helper()

	rawBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/"+id, bytes.NewReader(rawBody))
	req.Header.Set("Content-Type", "application/json")

	return withRouteID(req, id)
}

func withRouteID(req *http.Request, id string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id)

	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
}
