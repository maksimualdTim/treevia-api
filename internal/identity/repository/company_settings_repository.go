package repository

import (
	"context"

	"treevia.com/api/internal/db"
	"treevia.com/api/internal/identity/domain"
)

type CompanySettingsRepository struct {
	db *db.Client
}

func NewCompanySettingsRepository(
	db *db.Client,
) *CompanySettingsRepository {
	return &CompanySettingsRepository{
		db: db,
	}
}

func (r *CompanySettingsRepository) Create(
	ctx context.Context,
	settings *domain.CompanySettings,
) error {
	executor := r.db.Extract(ctx)

	query := `
		INSERT INTO company_settings (
			id,
			company_id,
			registration_identifier,
			referral_required
		)
		VALUES ($1, $2, $3, $4)
	`

	_, err := executor.Exec(
		ctx,
		query,
		settings.ID,
		settings.CompanyID,
		settings.RegistrationIdentifier,
		settings.ReferralRequired,
	)

	return err
}
