package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"effective-test/internal/subscription/dto"
	"effective-test/internal/subscription/entity"
	"effective-test/internal/subscription/service"
	"effective-test/pkg/errs"

	"github.com/google/uuid"
)

const (
	serviceTestPrice = 400
	serviceTestYear  = 2025
)

type repositoryStub struct {
	existing    entity.Subscription
	getErr      error
	createErr   error
	createInput entity.Subscription
	createCalls int
}

func (s *repositoryStub) GetByUserIDAndServiceName(
	_ context.Context,
	_ uuid.UUID,
	_ string,
) (entity.Subscription, error) {
	return s.existing, s.getErr
}

func (s *repositoryStub) Create(_ context.Context, subscription entity.Subscription) (entity.Subscription, error) {
	s.createCalls++
	s.createInput = subscription
	if s.createErr != nil {
		return entity.Subscription{}, s.createErr
	}

	return subscription, nil
}

func TestCreateSuccess(t *testing.T) {
	userID := uuid.New()
	repository := &repositoryStub{}
	subscriptionService := service.New(repository)
	startDate := time.Date(serviceTestYear, time.July, 1, 0, 0, 0, 0, time.UTC)

	result, err := subscriptionService.Create(context.Background(), dto.CreateSubscription{
		ServiceName: "Yandex Plus",
		Price:       serviceTestPrice,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     nil,
	})

	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if repository.createCalls != 1 {
		t.Fatalf("expected one create call, got %d", repository.createCalls)
	}
	if repository.createInput.PublicID == uuid.Nil {
		t.Fatal("expected generated public id")
	}
	if result.PublicID != repository.createInput.PublicID {
		t.Fatalf("expected result id %s, got %s", repository.createInput.PublicID, result.PublicID)
	}
	if result.StartDate != "07-2025" {
		t.Fatalf("expected start_date 07-2025, got %s", result.StartDate)
	}
}

func TestCreateReturnsConflictForDuplicate(t *testing.T) {
	repository := &repositoryStub{
		existing: entity.Subscription{
			ID:       1,
			PublicID: uuid.New(),
		},
	}
	subscriptionService := service.New(repository)

	_, err := subscriptionService.Create(context.Background(), newCreateRequest())

	assertErrorCode(t, err, errs.SubscriptionAlreadyExistsErrCode)
	if repository.createCalls != 0 {
		t.Fatalf("expected create not to be called, got %d calls", repository.createCalls)
	}
}

func TestCreateWrapsDuplicateLookupError(t *testing.T) {
	repository := &repositoryStub{getErr: errors.New("db failed")}
	subscriptionService := service.New(repository)

	_, err := subscriptionService.Create(context.Background(), newCreateRequest())

	assertErrorCode(t, err, errs.UnknownErrCode)
	if repository.createCalls != 0 {
		t.Fatalf("expected create not to be called, got %d calls", repository.createCalls)
	}
}

func TestCreateWrapsRepositoryCreateError(t *testing.T) {
	repository := &repositoryStub{createErr: errors.New("db failed")}
	subscriptionService := service.New(repository)

	_, err := subscriptionService.Create(context.Background(), newCreateRequest())

	assertErrorCode(t, err, errs.UnknownErrCode)
}

func newCreateRequest() dto.CreateSubscription {
	return dto.CreateSubscription{
		ServiceName: "Yandex Plus",
		Price:       serviceTestPrice,
		UserID:      uuid.New(),
		StartDate:   time.Date(serviceTestYear, time.July, 1, 0, 0, 0, 0, time.UTC),
		EndDate:     nil,
	}
}

func assertErrorCode(t *testing.T, err error, code errs.Code) {
	t.Helper()

	if err == nil {
		t.Fatal("expected error")
	}

	var domainErr *errs.Error
	if !errors.As(err, &domainErr) {
		t.Fatalf("expected domain error, got %T", err)
	}
	if domainErr.Code() != code {
		t.Fatalf("expected error code %d, got %d", code, domainErr.Code())
	}
}
