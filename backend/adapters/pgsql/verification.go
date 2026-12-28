package pgsql

import (
	"context"

	"backend/core/models"
	"backend/core/repos"

	"github.com/uptrace/bun"
)

type VerificationRepository struct {
	db bun.IDB
}

func NewVerificationRepository(db bun.IDB) repos.Verification {
	return &VerificationRepository{db: db}
}

func (r *VerificationRepository) WithTx(db bun.IDB) repos.Verification {
	return &VerificationRepository{db: db}
}

func (r *VerificationRepository) Create(ctx context.Context, data *models.Verification) error {
	_, err := r.db.NewInsert().Model(data).Exec(ctx)
	return toTerror(err)
}

func (r *VerificationRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.NewDelete().
		Model((*models.Verification)(nil)).
		Where("id = ?", id).
		Exec(ctx)

	return toTerror(err)
}

func (r *VerificationRepository) DeleteAllExpired(ctx context.Context) error {
	_, err := r.db.NewDelete().
		Model((*models.Verification)(nil)).
		Where("expires_at < now()").
		Exec(ctx)

	return toTerror(err)
}

func (r *VerificationRepository) DeleteAllForIdentityAndKind(ctx context.Context, identityID string, kind models.VerificationKind) error {
	_, err := r.db.NewDelete().
		Model((*models.Verification)(nil)).
		Where("identity_id = ? AND kind = ?", identityID, kind).
		Exec(ctx)

	return toTerror(err)
}

func (r *VerificationRepository) FindLatestActive(ctx context.Context, identityID string, kind models.VerificationKind) (*models.Verification, error) {
	var record models.Verification
	err := r.db.NewSelect().
		Model(&record).
		Where("identity_id = ? AND kind = ? AND expires_at > now()", identityID, kind).
		Order("created_at DESC").
		Limit(1).
		Scan(ctx)

	if err != nil {
		return nil, toTerror(err)
	}

	return &record, nil
}

// FindLatestActiveAndIncrementAttempts implements [repos.Verification].
func (r *VerificationRepository) FindLatestActiveAndIncrementAttempts(ctx context.Context, identityID string, kind models.VerificationKind) (*models.Verification, error) {
	var record models.Verification
	err := r.db.NewSelect().
		Model(&record).
		Where("identity_id = ? AND kind = ? AND expires_at > now()", identityID, kind).
		Order("created_at DESC").
		Limit(1).
		Scan(ctx)

	if err != nil {
		return nil, toTerror(err)
	}

	_, err = r.db.NewUpdate().
		Model(&record).
		Set("attempts = attempts + 1").
		Where("id = ?", record.ID).
		Exec(ctx)

	if err != nil {
		return nil, toTerror(err)
	}

	return &record, nil
}

// IncrementAttempts implements [repos.Verification].
func (r *VerificationRepository) IncrementAttempts(ctx context.Context, id string) error {
	_, err := r.db.NewUpdate().
		Model((*models.Verification)(nil)).
		Set("attempts = attempts + 1").
		Where("id = ?", id).
		Exec(ctx)

	return toTerror(err)
}
