package identity

import (
	"regexp"
	"strings"
	"uuid"

	"treevia.com/api/internal/httpx"
	"treevia.com/api/internal/identity/domain"
)

type RegisterCompanyRequest struct {
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	MiddleName     string `json:"middle_name"`
	Email          string `json:"email"`
	Password       string `json:"password"`
	PasswordRepeat string `json:"password_repeat"`
	CompanyName    string `json:"company_name"`
	CompanySlug    string `json:"company_slug"`
}

// Pre-compile the regex for performance
var companySlugRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,48}[a-z0-9]$`)
var companyNameRegex = regexp.MustCompile(`^[a-zA-Z0-9А-Яа-я\s.,'&()-]{2,100}$`)

func (r *RegisterCompanyRequest) Valid() httpx.ValidationProblems {
	problems := httpx.ValidationProblems{}

	//First Name
	if len(r.FirstName) == 0 {
		problems.Add("registration.first_name.required", "first_name field required")
	}
	//Last Name
	if len(r.LastName) == 0 {
		problems.Add("registration.last_name.required", "last_name field required")
	}

	// Email
	if len(r.Email) == 0 {
		problems.Add("registration.email.required", "email field required")
	} else if !strings.Contains(r.Email, "@") {
		problems.Add("registration.email.regexp", "must be a valid email address")
	}

	// Password
	if len(r.Password) == 0 {
		problems.Add("registration.password.required", "password required")
	} else if len(r.Password) < 10 {
		problems.Add("registration.password.min_length", "must be at least 10 characters long")
	}

	// Password Repeat
	if r.Password != r.PasswordRepeat {
		problems.Add("registration.password_repeat.mismatch", "password_repeat and password must be equal")
	}

	// Company Slug
	if len(r.CompanySlug) == 0 {
		problems.Add("registration.company_slug.required", "company_slug required")
	} else if len(r.CompanySlug) < 3 || len(r.CompanySlug) > 50 {
		problems.Add("registration.company_slug.length", "must be between 3 and 50 characters")
	} else if !companySlugRegex.MatchString(r.CompanySlug) {
		problems.Add("registration.company_slug.regexp", "must be lowercase alphanumeric, can contain hyphens, and cannot start/end with a hyphen")
	}

	// Company Name
	if len(strings.TrimSpace(r.CompanyName)) == 0 {
		problems.Add("registration.company_name.required", "company_name field required")
	} else if !companyNameRegex.MatchString(r.CompanyName) {
		problems.Add("registration.company_name.regexp", "company_name must be between 2 and 100 characters and contain only Latin, Cyrillic, numbers, or spaces")
	}

	if len(problems) == 0 {
		return nil
	}
	return problems
}

func (r *RegisterCompanyRequest) ToCompany() *domain.Company {
	return &domain.Company{
		ID:     uuid.NewV7(),
		Name:   r.CompanyName,
		Slug:   r.CompanySlug,
		Status: domain.CompanyStatusPending,
	}
}

func (r *RegisterCompanyRequest) ToUser() *domain.User {
	return &domain.User{
		ID:     uuid.NewV7(),
		Email:  r.Email,
		Status: domain.UserStatusPending,
	}
}

func (r *RegisterCompanyRequest) ToUserProfile(userID uuid.UUID) *domain.UserProfile {
	return &domain.UserProfile{
		ID:         uuid.NewV7(),
		UserID:     userID,
		FirstName:  r.FirstName,
		LastName:   r.LastName,
		MiddleName: &r.MiddleName,
	}
}
