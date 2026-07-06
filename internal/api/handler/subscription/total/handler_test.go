package total_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"effective-test/internal/api/handler/subscription/total"
	"effective-test/internal/subscription/dto"
	"effective-test/pkg/logger"

	"github.com/google/uuid"
)

const (
	totalHTTPCode = http.StatusOK
	totalPrice    = 1200
)

func TestMain(m *testing.M) {
	logger.TestInit()
	os.Exit(m.Run())
}

type calculatorStub struct {
	result dto.TotalCost
	err    error
	called bool
	input  dto.CalculateTotalCost
}

func (s *calculatorStub) CalculateTotalCost(_ context.Context, input dto.CalculateTotalCost) (dto.TotalCost, error) {
	s.called = true
	s.input = input
	return s.result, s.err
}

func TestHandlerSuccess(t *testing.T) {
	userID := uuid.New()
	provider := &calculatorStub{
		result: dto.TotalCost{TotalPrice: totalPrice},
	}
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/subscriptions/total-cost?start_date=07-2025&end_date=09-2025&user_id="+userID.String()+"&service_name=Yandex+Plus",
		http.NoBody,
	)
	rr := httptest.NewRecorder()

	total.New(provider).ServeHTTP(rr, req)

	if rr.Code != totalHTTPCode {
		t.Fatalf("expected status %d, got %d", totalHTTPCode, rr.Code)
	}
	if !provider.called {
		t.Fatal("expected provider to be called")
	}
	if provider.input.UserID == nil || *provider.input.UserID != userID {
		t.Fatalf("expected user_id %s, got %v", userID, provider.input.UserID)
	}
	if provider.input.ServiceName == nil || *provider.input.ServiceName != "Yandex Plus" {
		t.Fatalf("expected service_name Yandex Plus, got %v", provider.input.ServiceName)
	}
}

func TestHandlerSuccessWithoutFilters(t *testing.T) {
	provider := &calculatorStub{
		result: dto.TotalCost{TotalPrice: totalPrice},
	}
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/subscriptions/total-cost?start_date=07-2025&end_date=09-2025",
		http.NoBody,
	)
	rr := httptest.NewRecorder()

	total.New(provider).ServeHTTP(rr, req)

	if rr.Code != totalHTTPCode {
		t.Fatalf("expected status %d, got %d", totalHTTPCode, rr.Code)
	}
	if provider.input.UserID != nil {
		t.Fatalf("expected user_id filter to be nil, got %v", provider.input.UserID)
	}
	if provider.input.ServiceName != nil {
		t.Fatalf("expected service_name filter to be nil, got %v", provider.input.ServiceName)
	}
}

func TestHandlerValidationErrorDoesNotCallProvider(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "missing start date",
			url:  "/api/v1/subscriptions/total-cost?end_date=09-2025",
		},
		{
			name: "invalid start date",
			url:  "/api/v1/subscriptions/total-cost?start_date=7-2025&end_date=09-2025",
		},
		{
			name: "missing end date",
			url:  "/api/v1/subscriptions/total-cost?start_date=07-2025",
		},
		{
			name: "period is invalid",
			url:  "/api/v1/subscriptions/total-cost?start_date=10-2025&end_date=09-2025",
		},
		{
			name: "invalid user id",
			url:  "/api/v1/subscriptions/total-cost?start_date=07-2025&end_date=09-2025&user_id=bad-user-id",
		},
		{
			name: "invalid service name",
			url:  "/api/v1/subscriptions/total-cost?start_date=07-2025&end_date=09-2025&service_name=+Yandex+Plus",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &calculatorStub{}
			req := httptest.NewRequest(http.MethodGet, tt.url, http.NoBody)
			rr := httptest.NewRecorder()

			total.New(provider).ServeHTTP(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", rr.Code)
			}
			if provider.called {
				t.Fatal("expected provider not to be called")
			}
		})
	}
}
