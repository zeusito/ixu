package authn

import (
	"context"

	"backend/core/models"
)

type Service interface {
	SendOTP(ctx context.Context, req *models.SendOTPRequest) error
	VerifyOTP(ctx context.Context, req *models.VerifyOTPRequest) (*models.SignInResponse, error)
}
