package list_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"effective-test/internal/api/handler/subscription/list"
	"effective-test/internal/subscription/dto"
	"effective-test/pkg/logger"

	"github.com/google/uuid"
)

const (
	listHTTPCode   = http.StatusOK
	listTestLimit  = 10
	listTestOffset = 5
)

func TestMain(m *testing.M) {
	logger.TestInit()
	os.Exit(m.Run())
}

type listerStub struct {
	result []dto.Subscription
	err    error
	called bool
	input  dto.ListSubscriptions
}

func (s *listerStub) List(_ context.Context, input dto.ListSubscriptions) ([]dto.Subscription, error) {
	s.called = true
	s.input = input
	return s.result, s.err
}

func TestHandlerSuccess(t *testing.T) {
	subscriptionID := uuid.New()
	provider := &listerStub{
		result: []dto.Subscription{
			{
				PublicID:    subscriptionID,
				ServiceName: "Yandex Plus",
				Price:       400,
				UserID:      uuid.New(),
				StartDate:   "07-2025",
				EndDate:     nil,
			},
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions?limit=10&offset=5", http.NoBody)
	rr := httptest.NewRecorder()

	list.New(provider).ServeHTTP(rr, req)

	if rr.Code != listHTTPCode {
		t.Fatalf("expected status %d, got %d", listHTTPCode, rr.Code)
	}
	if !provider.called {
		t.Fatal("expected provider to be called")
	}
	if provider.input.Limit != listTestLimit {
		t.Fatalf("expected limit %d, got %d", listTestLimit, provider.input.Limit)
	}
	if provider.input.Offset != listTestOffset {
		t.Fatalf("expected offset %d, got %d", listTestOffset, provider.input.Offset)
	}
}

func TestHandlerUsesDefaultQuery(t *testing.T) {
	provider := &listerStub{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions", http.NoBody)
	rr := httptest.NewRecorder()

	list.New(provider).ServeHTTP(rr, req)

	if rr.Code != listHTTPCode {
		t.Fatalf("expected status %d, got %d", listHTTPCode, rr.Code)
	}
	if provider.input.Limit != 20 {
		t.Fatalf("expected default limit 20, got %d", provider.input.Limit)
	}
	if provider.input.Offset != 0 {
		t.Fatalf("expected default offset 0, got %d", provider.input.Offset)
	}
}

func TestHandlerValidationErrorDoesNotCallProvider(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "invalid limit format",
			url:  "/api/v1/subscriptions?limit=bad&offset=0",
		},
		{
			name: "limit is too small",
			url:  "/api/v1/subscriptions?limit=0&offset=0",
		},
		{
			name: "limit is too big",
			url:  "/api/v1/subscriptions?limit=101&offset=0",
		},
		{
			name: "invalid offset format",
			url:  "/api/v1/subscriptions?limit=10&offset=bad",
		},
		{
			name: "offset is negative",
			url:  "/api/v1/subscriptions?limit=10&offset=-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &listerStub{}
			req := httptest.NewRequest(http.MethodGet, tt.url, http.NoBody)
			rr := httptest.NewRecorder()

			list.New(provider).ServeHTTP(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", rr.Code)
			}
			if provider.called {
				t.Fatal("expected provider not to be called")
			}
		})
	}
}
