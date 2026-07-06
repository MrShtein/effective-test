package entity

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          int
	PublicID    uuid.UUID
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

func NewSubscription(serviceName string, price int, userID uuid.UUID, startDate time.Time, endDate *time.Time) Subscription {
	return Subscription{
		ID:          0,
		PublicID:    uuid.New(),
		ServiceName: serviceName,
		Price:       price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
		CreatedAt:   time.Now(),
		UpdatedAt:   nil,
	}
}

func (s Subscription) IsZero() bool {
	return s.ID == 0 && s.PublicID == uuid.Nil
}
