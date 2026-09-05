package domain

import (
	"time"

	"uuid"
)

type UserProfile struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	FirstName  string
	LastName   string
	MiddleName *string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
