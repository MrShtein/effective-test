package dbmodel

import (
	"database/sql"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          sql.NullInt64
	PublicID    uuid.UUID
	ServiceName sql.NullString
	Price       sql.NullInt64
	UserID      uuid.UUID
	StartDate   sql.NullTime
	EndDate     sql.NullTime
	CreatedAt   sql.NullTime
	UpdatedAt   sql.NullTime
}
