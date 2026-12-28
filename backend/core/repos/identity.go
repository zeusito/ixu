package repos

import (
	"context"
	"time"

	"backend/core/models"
)

type Identity interface {
	Create(ctx context.Context, data *models.Identity) error
	FindOneByIDOrEmail(ctx context.Context, value string) (*models.Identity, error)
	UpdateEmailVerifiedAt(ctx context.Context, id string, verifiedAt time.Time) error
}
