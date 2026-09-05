package repository

import (
	"context"

	"treevia.com/api/internal/db"
	"treevia.com/api/internal/identity/domain"
)

type CompanyMembershipRepository struct {
	db *db.Client
}

func NewCompanyMembershipRepository(
	db *db.Client,
) *CompanyMembershipRepository {
	return &CompanyMembershipRepository{
		db: db,
	}
}

func (r *CompanyMembershipRepository) Create(
	ctx context.Context,
	membership *domain.CompanyMembership,
) error {
	executor := r.db.Extract(ctx)

	query := `
		INSERT INTO company_memberships (
			id,
			company_id,
			user_id,
			role,
			status
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := executor.Exec(
		ctx,
		query,
		membership.ID,
		membership.CompanyID,
		membership.UserID,
		membership.Role,
		membership.Status,
	)

	return err
}
