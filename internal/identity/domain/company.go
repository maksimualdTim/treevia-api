package domain

import (
	"time"

	"uuid"
)

type CompanyStatus string

const (
	CompanyStatusActive   CompanyStatus = "active"
	CompanyStatusDisabled CompanyStatus = "disabled"
	CompanyStatusPending  CompanyStatus = "pending"
)

type Company struct {
	ID        uuid.UUID
	Name      string
	Slug      string
	Status    CompanyStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}
