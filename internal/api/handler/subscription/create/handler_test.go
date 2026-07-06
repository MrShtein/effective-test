package create_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"effective-test/internal/api/apperrors"
	"effective-test/internal/api/handler/subscription/create"
	"effective-test/internal/subscription/dto"
	"effective-test/pkg/errs"
	"effective-test/pkg/logger"

	"github.com/google/uuid"
)

const (
	testPrice       = 400
	createdHTTPCode = http.StatusCreated
)

func TestMain(m *testing.M) {
	logger.TestInit()
	os.Exit(m.Run())
}

type creatorStub struct {
	result dto.Subscription
	err    error
	called bool
	input  dto.CreateSubscription
}

func (s *creatorStub) Create(_ context.Context, input dto.CreateSubscription) (dto.Subscription, error) {
	s.called = true
	s.input = input
	return s.result, s.err
}

func TestHandlerSuccess(t *testing.T) {
	userID := uuid.New()
	subscriptionID := uuid.New()
	provider := &creatorStub{
		result: dto.Subscription{
			PublicID:    subscriptionID,
			ServiceName: "Yandex Plus",
			Price:       testPrice,
			UserID:      userID,
			StartDate:   "07-2025",
			EndDate:     nil,
		},
	}

	req := newJSONRequest(t, map[string]any{
		"service_name": "Yandex Plus",
		"price":        testPrice,
		"user_id":      userID.String(),
		"start_date":   "07-2025",
	})
	rr := httptest.NewRecorder()

	create.New(provider).ServeHTTP(rr, req)

	if rr.Code != createdHTTPCode {
		t.Fatalf("expected status %d, got %d", createdHTTPCode, rr.Code)
	}
	if !provider.called {
		t.Fatal("expected provider to be called")
	}
	if provider.input.ServiceName != "Yandex Plus" {
		t.Fatalf("expected service_name to be passed, got %s", provider.input.ServiceName)
	}
	if provider.input.Price != testPrice {
		t.Fatalf("expected price to be passed, got %d", provider.input.Price)
	}
	if provider.input.UserID != userID {
		t.Fatalf("expected user_id to be passed, got %s", provider.input.UserID)
	}
}

func TestHandlerValidationErrorDoesNotCallProvider(t *testing.T) {
	tests := []struct {
		name string
		body map[string]any
	}{
		{
			name: "invalid service name",
			body: map[string]any{
				"service_name": " Yandex Plus",
				"price":        testPrice,
				"user_id":      uuid.NewString(),
				"start_date":   "07-2025",
			},
		},
		{
			name: "invalid price",
			body: map[string]any{
				"service_name": "Yandex Plus",
				"price":        0,
				"user_id":      uuid.NewString(),
				"start_date":   "07-2025",
			},
		},
		{
			name: "invalid user id",
			body: map[string]any{
				"service_name": "Yandex Plus",
				"price":        testPrice,
				"user_id":      "bad-user-id",
				"start_date":   "07-2025",
			},
		},
		{
			name: "invalid start date",
			body: map[string]any{
				"service_name": "Yandex Plus",
				"price":        testPrice,
				"user_id":      uuid.NewString(),
				"start_date":   "7-2025",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &creatorStub{}
			req := newJSONRequest(t, tt.body)
			rr := httptest.NewRecorder()

			create.New(provider).ServeHTTP(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", rr.Code)
			}
			if provider.called {
				t.Fatal("expected provider not to be called")
			}
		})
	}
}

func TestHandlerReturnsBadRequestForInvalidJSON(t *testing.T) {
	provider := &creatorStub{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	create.New(provider).ServeHTTP(rr, req)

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
				"price":        testPrice,
				"user_id":      "bad-user-id",
				"start_date":   "07-2025",
			},
		},
		{
			name: "invalid start date",
			body: map[string]any{
				"service_name": "Yandex Plus",
				"price":        testPrice,
				"user_id":      uuid.NewString(),
				"start_date":   "7-2025",
			},
		},
		{
			name: "invalid end date",
			body: map[string]any{
				"service_name": "Yandex Plus",
				"price":        testPrice,
				"user_id":      uuid.NewString(),
				"start_date":   "07-2025",
				"end_date":     "13-2025",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &creatorStub{}
			req := newJSONRequest(t, tt.body)
			rr := httptest.NewRecorder()

			create.New(provider).ServeHTTP(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", rr.Code)
			}
			if provider.called {
				t.Fatal("expected provider not to be called")
			}
		})
	}
}

func TestHandlerReturnsConflictForDuplicate(t *testing.T) {
	provider := &creatorStub{
		err: apperrors.MakeError(
			errs.Exist,
			errs.SubscriptionAlreadyExistsErrCode,
			"service_name",
			errs.SubscriptionAlreadyExistsErrMsg,
		),
	}
	req := newJSONRequest(t, map[string]any{
		"service_name": "Yandex Plus",
		"price":        testPrice,
		"user_id":      uuid.NewString(),
		"start_date":   "07-2025",
	})
	rr := httptest.NewRecorder()

	create.New(provider).ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", rr.Code)
	}
}

func newJSONRequest(t *testing.T, body map[string]any) *http.Request {
	t.Helper()

	rawBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions", bytes.NewReader(rawBody))
	req.Header.Set("Content-Type", "application/json")

	return req
}
