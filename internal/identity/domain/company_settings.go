package domain

import (
	"time"

	"uuid"
)

type RegistrationIdentifierType string

const (
	RegistrationIdentifierEmail         RegistrationIdentifierType = "email"
	RegistrationIdentifierPhone         RegistrationIdentifierType = "phone"
	RegistrationIdentifierEmailOrPhone  RegistrationIdentifierType = "email_or_phone"
	RegistrationIdentifierEmailAndPhone RegistrationIdentifierType = "email_and_phone"
)

type CompanySettings struct {
	ID                     uuid.UUID
	CompanyID              uuid.UUID
	RegistrationIdentifier RegistrationIdentifierType
	ReferralRequired       bool
	CreatedAt              time.Time
	UpdatedAt              time.Time
}
