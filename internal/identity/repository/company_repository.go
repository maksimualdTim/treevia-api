package repository

import (
	"context"

	"treevia.com/api/internal/db"
	"treevia.com/api/internal/identity/domain"
)

type CompanyRepository struct {
	db *db.Client
}

func NewCompanyRepository(db *db.Client) *CompanyRepository {
	return &CompanyRepository{
		db: db,
	}
}

func (r *CompanyRepository) Create(
	ctx context.Context,
	company *domain.Company,
) error {
	executor := r.db.Extract(ctx)

	query := `
		INSERT INTO companies (
			id,
			name,
			slug,
			status
		)
		VALUES ($1, $2, $3, $4)
	`

	_, err := executor.Exec(
		ctx,
		query,
		company.ID,
		company.Name,
		company.Slug,
		company.Status,
	)

	return err
}
