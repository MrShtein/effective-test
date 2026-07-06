package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateSubscription struct {
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
}

type UpdateSubscription struct {
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
}

type ListSubscriptions struct {
	Limit  int
	Offset int
}

type CalculateTotalCost struct {
	StartDate   time.Time
	EndDate     time.Time
	UserID      *uuid.UUID
	ServiceName *string
}

type TotalCost struct {
	TotalPrice int `json:"total_price"`
}

type Subscription struct {
	PublicID    uuid.UUID  `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   string     `json:"start_date"`
	EndDate     *string    `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}
