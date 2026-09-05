package repository

import (
	"context"

	"treevia.com/api/internal/db"
	"treevia.com/api/internal/identity/domain"
)

type UserRepository struct {
	db *db.Client
}

func NewUserRepository(db *db.Client) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(
	ctx context.Context,
	user *domain.User,
) error {
	executor := r.db.Extract(ctx)

	query := `
		INSERT INTO users (
			id,
			email,
			password_hash,
			email_verified_at,
			status
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := executor.Exec(
		ctx,
		query,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.EmailVerifiedAt,
		user.Status,
	)

	return err
}
