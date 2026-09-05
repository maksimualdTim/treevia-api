package identity

import (
	"context"
	"fmt"
	"uuid"

	"treevia.com/api/internal/db"
	"treevia.com/api/internal/identity/domain"
)

type CompanyRepository interface {
	Create(ctx context.Context, company *domain.Company) error
}
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
}
type UserProfileRepository interface {
	Create(ctx context.Context, userProfile *domain.UserProfile) error
}
type CompanyMembershipRepository interface {
	Create(ctx context.Context, companyMembership *domain.CompanyMembership) error
}
type CompanySettingsRepository interface {
	Create(ctx context.Context, companySettings *domain.CompanySettings) error
}

type registerService struct {
	transactor          db.Transactor
	companyRepo         CompanyRepository
	userRepo            UserRepository
	userProfileRepo     UserProfileRepository
	membershipRepo      CompanyMembershipRepository
	companySettingsRepo CompanySettingsRepository
}

func NewRegisterServiceCompany(
	transactor db.Transactor,
	companyRepo CompanyRepository,
	userRepo UserRepository,
	userProfileRepo UserProfileRepository,
	membershipRepo CompanyMembershipRepository,
	companySettingsRepo CompanySettingsRepository,
) *registerService {
	return &registerService{
		transactor:          transactor,
		companyRepo:         companyRepo,
		userRepo:            userRepo,
		userProfileRepo:     userProfileRepo,
		membershipRepo:      membershipRepo,
		companySettingsRepo: companySettingsRepo,
	}
}

func (s *registerService) registerCompany(ctx context.Context, request *RegisterCompanyRequest) error {
	// 2. Подготовка доменных сущностей с UUID
	company := request.ToCompany()
	user := request.ToUser()

	hash, err := HashPassword(request.Password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	user.PasswordHash = hash

	userProfile := request.ToUserProfile(user.ID)

	membership := &domain.CompanyMembership{
		ID:        uuid.NewV7(),
		CompanyID: company.ID,
		UserID:    user.ID,
		Role:      domain.MembershipRoleOwner,
		Status:    domain.MembershipStatusActive,
	}

	settings := &domain.CompanySettings{
		ID:                     uuid.NewV7(),
		CompanyID:              company.ID,
		RegistrationIdentifier: domain.RegistrationIdentifierEmailOrPhone,
		ReferralRequired:       false,
	}

	// 3. Выполнение операций внутри атомарной транзакции
	return s.transactor.WithinTransaction(ctx, func(txCtx context.Context) error {
		// 1. Create company
		if err := s.companyRepo.Create(txCtx, company); err != nil {
			return fmt.Errorf("create company: %w", err)
		}

		// 2. Create user
		if err := s.userRepo.Create(txCtx, user); err != nil {
			return fmt.Errorf("create user: %w", err)
		}

		// 3. Create user profile
		if err := s.userProfileRepo.Create(txCtx, userProfile); err != nil {
			return fmt.Errorf("create user profile: %w", err)
		}

		// 4. Create company membership
		if err := s.membershipRepo.Create(txCtx, membership); err != nil {
			return fmt.Errorf("create company membership: %w", err)
		}

		// 5. Create company settings
		if err := s.companySettingsRepo.Create(txCtx, settings); err != nil {
			return fmt.Errorf("create company settings: %w", err)
		}

		return nil
	})
}
