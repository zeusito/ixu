package pgsql

import (
	"context"
	"time"

	"backend/core/models"
	"backend/core/repos"

	"github.com/uptrace/bun"
)

type IdentityRepository struct {
	db bun.IDB
}

func NewIdentityRepository(db bun.IDB) repos.Identity {
	return &IdentityRepository{db: db}
}

func (r *IdentityRepository) WithTx(tx bun.Tx) repos.Identity {
	return &IdentityRepository{db: tx}
}

func (r *IdentityRepository) Create(ctx context.Context, data *models.Identity) error {
	if _, err := r.db.NewInsert().Model(data).Exec(ctx); err != nil {
		return toTerror(err)
	}
	return nil
}

func (r *IdentityRepository) FindOneByIDOrEmail(ctx context.Context, value string) (*models.Identity, error) {
	var record models.Identity

	err := r.db.NewSelect().
		Model(&record).
		Where("id = ? OR lower(email) = lower(?)", value, value).
		Limit(1).
		Scan(ctx)

	if err != nil {
		return nil, toTerror(err)
	}

	return &record, nil
}

func (r *IdentityRepository) UpdateEmailVerifiedAt(ctx context.Context, id string, verifiedAt time.Time) error {
	_, err := r.db.NewUpdate().
		Model((*models.Identity)(nil)).
		Set("email_verified_at = ?", verifiedAt).
		Set("updated_at = ?", time.Now()).
		Where("id = ?", id).
		Exec(ctx)

	if err != nil {
		return toTerror(err)
	}

	return nil
}
