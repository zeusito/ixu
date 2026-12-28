package repos

import (
	"context"

	"backend/core/models"
)

type Verification interface {
	Create(ctx context.Context, v *models.Verification) error
	FindLatestActiveAndIncrementAttempts(ctx context.Context, identityID string, kind models.VerificationKind) (*models.Verification, error)
	FindLatestActive(ctx context.Context, identityID string, kind models.VerificationKind) (*models.Verification, error)
	IncrementAttempts(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
	DeleteAllForIdentityAndKind(ctx context.Context, identityID string, kind models.VerificationKind) error
	DeleteAllExpired(ctx context.Context) error
}
