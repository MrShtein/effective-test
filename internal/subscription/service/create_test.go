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
	existing           entity.Subscription
	foundByPublicID    entity.Subscription
	getErr             error
	getByPublicIDErr   error
	createErr          error
	updateErr          error
	deleteErr          error
	listErr            error
	calculateErr       error
	createInput        entity.Subscription
	updateInput        entity.Subscription
	listResult         []entity.Subscription
	costSubscriptions  []entity.Subscription
	deleted            entity.Subscription
	listInput          dto.ListSubscriptions
	calculateInput     dto.CalculateTotalCost
	getByPublicIDInput uuid.UUID
	deleteInput        uuid.UUID
	createCalls        int
	updateCalls        int
	deleteCalls        int
	listCalls          int
	calculateCalls     int
	getByPublicIDCalls int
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

func (s *repositoryStub) Update(_ context.Context, subscription entity.Subscription) (entity.Subscription, error) {
	s.updateCalls++
	s.updateInput = subscription
	if s.updateErr != nil {
		return entity.Subscription{}, s.updateErr
	}

	return subscription, nil
}

func (s *repositoryStub) Delete(_ context.Context, id uuid.UUID) (entity.Subscription, error) {
	s.deleteCalls++
	s.deleteInput = id
	if s.deleteErr != nil {
		return entity.Subscription{}, s.deleteErr
	}

	return s.deleted, nil
}

func (s *repositoryStub) List(_ context.Context, input dto.ListSubscriptions) ([]entity.Subscription, error) {
	s.listCalls++
	s.listInput = input
	if s.listErr != nil {
		return nil, s.listErr
	}

	return s.listResult, nil
}

func (s *repositoryStub) GetByTotalCostPeriod(
	_ context.Context,
	input dto.CalculateTotalCost,
) ([]entity.Subscription, error) {
	s.calculateCalls++
	s.calculateInput = input
	if s.calculateErr != nil {
		return nil, s.calculateErr
	}

	return s.costSubscriptions, nil
}

func (s *repositoryStub) GetByPublicID(_ context.Context, id uuid.UUID) (entity.Subscription, error) {
	s.getByPublicIDCalls++
	s.getByPublicIDInput = id

	return s.foundByPublicID, s.getByPublicIDErr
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

func TestGetByIDSuccess(t *testing.T) {
	publicID := uuid.New()
	userID := uuid.New()
	repository := &repositoryStub{
		foundByPublicID: entity.Subscription{
			ID:          1,
			PublicID:    publicID,
			ServiceName: "Yandex Plus",
			Price:       serviceTestPrice,
			UserID:      userID,
			StartDate:   time.Date(serviceTestYear, time.July, 1, 0, 0, 0, 0, time.UTC),
			CreatedAt:   time.Date(serviceTestYear, time.July, 1, 0, 0, 0, 0, time.UTC),
		},
	}
	subscriptionService := service.New(repository)

	result, err := subscriptionService.GetByID(context.Background(), publicID)

	if err != nil {
		t.Fatalf("GetByID() unexpected error: %v", err)
	}
	if repository.getByPublicIDCalls != 1 {
		t.Fatalf("expected one get call, got %d", repository.getByPublicIDCalls)
	}
	if repository.getByPublicIDInput != publicID {
		t.Fatalf("expected id %s, got %s", publicID, repository.getByPublicIDInput)
	}
	if result.PublicID != publicID {
		t.Fatalf("expected result id %s, got %s", publicID, result.PublicID)
	}
	if result.UserID != userID {
		t.Fatalf("expected user_id %s, got %s", userID, result.UserID)
	}
	if result.StartDate != "07-2025" {
		t.Fatalf("expected start_date 07-2025, got %s", result.StartDate)
	}
}

func TestGetByIDReturnsNotFound(t *testing.T) {
	repository := &repositoryStub{}
	subscriptionService := service.New(repository)

	_, err := subscriptionService.GetByID(context.Background(), uuid.New())

	assertErrorCode(t, err, errs.SubscriptionNotFoundErrCode)
}

func TestGetByIDWrapsRepositoryError(t *testing.T) {
	repository := &repositoryStub{getByPublicIDErr: errors.New("db failed")}
	subscriptionService := service.New(repository)

	_, err := subscriptionService.GetByID(context.Background(), uuid.New())

	assertErrorCode(t, err, errs.UnknownErrCode)
}

func TestUpdateSuccess(t *testing.T) {
	publicID := uuid.New()
	userID := uuid.New()
	repository := &repositoryStub{
		foundByPublicID: entity.Subscription{
			ID:          1,
			PublicID:    publicID,
			ServiceName: "Yandex Plus",
			Price:       serviceTestPrice,
			UserID:      userID,
			StartDate:   time.Date(serviceTestYear, time.July, 1, 0, 0, 0, 0, time.UTC),
			CreatedAt:   time.Date(serviceTestYear, time.July, 1, 0, 0, 0, 0, time.UTC),
		},
		existing: entity.Subscription{
			ID:       1,
			PublicID: publicID,
		},
	}
	subscriptionService := service.New(repository)

	result, err := subscriptionService.Update(context.Background(), publicID, newUpdateRequest(userID))

	if err != nil {
		t.Fatalf("Update() unexpected error: %v", err)
	}
	if repository.updateCalls != 1 {
		t.Fatalf("expected one update call, got %d", repository.updateCalls)
	}
	if repository.updateInput.PublicID != publicID {
		t.Fatalf("expected update id %s, got %s", publicID, repository.updateInput.PublicID)
	}
	if repository.updateInput.UpdatedAt == nil {
		t.Fatal("expected updated_at to be set")
	}
	if result.PublicID != publicID {
		t.Fatalf("expected result id %s, got %s", publicID, result.PublicID)
	}
	if result.StartDate != "07-2025" {
		t.Fatalf("expected start_date 07-2025, got %s", result.StartDate)
	}
}

func TestUpdateReturnsNotFound(t *testing.T) {
	repository := &repositoryStub{}
	subscriptionService := service.New(repository)

	_, err := subscriptionService.Update(context.Background(), uuid.New(), newUpdateRequest(uuid.New()))

	assertErrorCode(t, err, errs.SubscriptionNotFoundErrCode)
	if repository.updateCalls != 0 {
		t.Fatalf("expected update not to be called, got %d calls", repository.updateCalls)
	}
}

func TestUpdateReturnsConflictForDuplicate(t *testing.T) {
	publicID := uuid.New()
	repository := &repositoryStub{
		foundByPublicID: entity.Subscription{
			ID:       1,
			PublicID: publicID,
		},
		existing: entity.Subscription{
			ID:       2,
			PublicID: uuid.New(),
		},
	}
	subscriptionService := service.New(repository)

	_, err := subscriptionService.Update(context.Background(), publicID, newUpdateRequest(uuid.New()))

	assertErrorCode(t, err, errs.SubscriptionAlreadyExistsErrCode)
	if repository.updateCalls != 0 {
		t.Fatalf("expected update not to be called, got %d calls", repository.updateCalls)
	}
}

func TestUpdateWrapsRepositoryError(t *testing.T) {
	repository := &repositoryStub{
		foundByPublicID: entity.Subscription{
			ID:       1,
			PublicID: uuid.New(),
		},
		updateErr: errors.New("db failed"),
	}
	subscriptionService := service.New(repository)

	_, err := subscriptionService.Update(context.Background(), uuid.New(), newUpdateRequest(uuid.New()))

	assertErrorCode(t, err, errs.UnknownErrCode)
}

func TestDeleteSuccess(t *testing.T) {
	publicID := uuid.New()
	repository := &repositoryStub{
		deleted: entity.Subscription{
			ID:       1,
			PublicID: publicID,
		},
	}
	subscriptionService := service.New(repository)

	err := subscriptionService.Delete(context.Background(), publicID)

	if err != nil {
		t.Fatalf("Delete() unexpected error: %v", err)
	}
	if repository.deleteCalls != 1 {
		t.Fatalf("expected one delete call, got %d", repository.deleteCalls)
	}
	if repository.deleteInput != publicID {
		t.Fatalf("expected id %s, got %s", publicID, repository.deleteInput)
	}
}

func TestDeleteReturnsNotFound(t *testing.T) {
	repository := &repositoryStub{}
	subscriptionService := service.New(repository)

	err := subscriptionService.Delete(context.Background(), uuid.New())

	assertErrorCode(t, err, errs.SubscriptionNotFoundErrCode)
}

func TestDeleteWrapsRepositoryError(t *testing.T) {
	repository := &repositoryStub{deleteErr: errors.New("db failed")}
	subscriptionService := service.New(repository)

	err := subscriptionService.Delete(context.Background(), uuid.New())

	assertErrorCode(t, err, errs.UnknownErrCode)
}

func TestListSuccess(t *testing.T) {
	publicID := uuid.New()
	userID := uuid.New()
	repository := &repositoryStub{
		listResult: []entity.Subscription{
			{
				ID:          1,
				PublicID:    publicID,
				ServiceName: "Yandex Plus",
				Price:       serviceTestPrice,
				UserID:      userID,
				StartDate:   time.Date(serviceTestYear, time.July, 1, 0, 0, 0, 0, time.UTC),
				CreatedAt:   time.Date(serviceTestYear, time.July, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}
	subscriptionService := service.New(repository)

	result, err := subscriptionService.List(context.Background(), dto.ListSubscriptions{Limit: 20, Offset: 0})

	if err != nil {
		t.Fatalf("List() unexpected error: %v", err)
	}
	if repository.listCalls != 1 {
		t.Fatalf("expected one list call, got %d", repository.listCalls)
	}
	if repository.listInput.Limit != 20 {
		t.Fatalf("expected limit 20, got %d", repository.listInput.Limit)
	}
	if len(result) != 1 {
		t.Fatalf("expected one subscription, got %d", len(result))
	}
	if result[0].PublicID != publicID {
		t.Fatalf("expected result id %s, got %s", publicID, result[0].PublicID)
	}
	if result[0].UserID != userID {
		t.Fatalf("expected user_id %s, got %s", userID, result[0].UserID)
	}
	if result[0].StartDate != "07-2025" {
		t.Fatalf("expected start_date 07-2025, got %s", result[0].StartDate)
	}
}

func TestListWrapsRepositoryError(t *testing.T) {
	repository := &repositoryStub{listErr: errors.New("db failed")}
	subscriptionService := service.New(repository)

	_, err := subscriptionService.List(context.Background(), dto.ListSubscriptions{Limit: 20, Offset: 0})

	assertErrorCode(t, err, errs.UnknownErrCode)
}

func TestCalculateTotalCostSuccess(t *testing.T) {
	userID := uuid.New()
	serviceName := "Yandex Plus"
	repository := &repositoryStub{
		costSubscriptions: []entity.Subscription{
			newCostSubscription(time.July, newCostEndDate(time.August)),
			newCostSubscription(time.June, nil),
			newCostSubscription(time.September, newCostEndDate(time.December)),
		},
	}
	subscriptionService := service.New(repository)
	request := dto.CalculateTotalCost{
		StartDate:   time.Date(serviceTestYear, time.July, 1, 0, 0, 0, 0, time.UTC),
		EndDate:     time.Date(serviceTestYear, time.September, 1, 0, 0, 0, 0, time.UTC),
		UserID:      &userID,
		ServiceName: &serviceName,
	}

	result, err := subscriptionService.CalculateTotalCost(context.Background(), request)

	if err != nil {
		t.Fatalf("CalculateTotalCost() unexpected error: %v", err)
	}
	if repository.calculateCalls != 1 {
		t.Fatalf("expected one calculate call, got %d", repository.calculateCalls)
	}
	if repository.calculateInput.UserID == nil || *repository.calculateInput.UserID != userID {
		t.Fatalf("expected user_id %s, got %v", userID, repository.calculateInput.UserID)
	}
	expectedMonths := 2 + 3 + 1
	expectedPrice := serviceTestPrice * expectedMonths
	if result.TotalPrice != expectedPrice {
		t.Fatalf("expected total price %d, got %d", expectedPrice, result.TotalPrice)
	}
}

func TestCalculateTotalCostWrapsRepositoryError(t *testing.T) {
	repository := &repositoryStub{calculateErr: errors.New("db failed")}
	subscriptionService := service.New(repository)

	_, err := subscriptionService.CalculateTotalCost(context.Background(), newCalculateTotalCostRequest())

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

func newCalculateTotalCostRequest() dto.CalculateTotalCost {
	return dto.CalculateTotalCost{
		StartDate: time.Date(serviceTestYear, time.July, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(serviceTestYear, time.September, 1, 0, 0, 0, 0, time.UTC),
	}
}

func newCostSubscription(startMonth time.Month, endDate *time.Time) entity.Subscription {
	return entity.Subscription{
		ID:          1,
		PublicID:    uuid.New(),
		ServiceName: "Yandex Plus",
		Price:       serviceTestPrice,
		UserID:      uuid.New(),
		StartDate:   time.Date(serviceTestYear, startMonth, 1, 0, 0, 0, 0, time.UTC),
		EndDate:     endDate,
	}
}

func newCostEndDate(month time.Month) *time.Time {
	return new(time.Date(serviceTestYear, month, 1, 0, 0, 0, 0, time.UTC))
}

func newUpdateRequest(userID uuid.UUID) dto.UpdateSubscription {
	return dto.UpdateSubscription{
		ServiceName: "Yandex Plus",
		Price:       serviceTestPrice,
		UserID:      userID,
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
