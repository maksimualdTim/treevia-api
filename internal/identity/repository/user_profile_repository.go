package repository

import (
	"context"

	"treevia.com/api/internal/db"
	"treevia.com/api/internal/identity/domain"
)

type UserProfileRepository struct {
	db *db.Client
}

func NewUserProfileRepository(db *db.Client) *UserProfileRepository {
	return &UserProfileRepository{
		db: db,
	}
}

func (r *UserProfileRepository) Create(
	ctx context.Context,
	profile *domain.UserProfile,
) error {
	executor := r.db.Extract(ctx)

	query := `
		INSERT INTO user_profiles (
			id,
			user_id,
			first_name,
			last_name,
			middle_name
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := executor.Exec(
		ctx,
		query,
		profile.ID,
		profile.UserID,
		profile.FirstName,
		profile.LastName,
		profile.MiddleName,
	)

	return err
}
