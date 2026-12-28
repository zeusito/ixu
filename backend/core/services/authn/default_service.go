package authn

import (
	"context"
	"log/slog"
	"time"

	"backend/core/models"
	"backend/core/repos"
	"backend/platform/logger"
	"backend/platform/mailer"
	"backend/platform/terrors"
	"backend/platform/toolbox"
	"backend/platform/toolbox/hasher"
)

type DefaultService struct {
	idRepo           repos.Identity
	verificationRepo repos.Verification
	hmacHasher       hasher.Hasher
	theMailer        mailer.Mailer
	devMode          bool
}

func NewDefaultService(idRepo repos.Identity, verificationRepo repos.Verification, hmacHasher hasher.Hasher, tm mailer.Mailer, devMode bool) Service {
	return &DefaultService{idRepo: idRepo, verificationRepo: verificationRepo, hmacHasher: hmacHasher, theMailer: tm, devMode: devMode}
}

func (s *DefaultService) SendOTP(ctx context.Context, req *models.SendOTPRequest) error {
	log := logger.NewWithContext(ctx)
	now := time.Now().UTC()

	// Build a base error object for consistent error handling throughout the function.
	errBuilder := terrors.ErrPreconditionFailed().Domain("authn")

	log.Info("sending OTP to email", slog.String("email", req.Email))

	record, err := s.idRepo.FindOneByIDOrEmail(ctx, req.Email)
	if err != nil {
		log.Error("failed to get identity by email", slog.String("email", req.Email), slog.Any("error", err))
		return errBuilder.Errorf("inactive account")
	}

	if record.State != models.IdentityStateActive {
		log.Error("inactive account", slog.String("email", req.Email))
		return errBuilder.Errorf("inactive account")
	}

	// Check 60-second cooldown on recent active verification
	activeVerification, _ := s.verificationRepo.FindLatestActive(ctx, record.ID, models.VerificationKindEmailOTP)
	if activeVerification != nil && time.Since(activeVerification.CreatedAt) < 60*time.Second {
		log.Error("cooldown violation for recent active verification", slog.String("service", "SendOTP"))
		return errBuilder.Errorf("cooldown violation for recent active verification")
	}

	// Invalidate any prior pending OTPs for this identity, preventing a race condition
	if err := s.verificationRepo.DeleteAllForIdentityAndKind(ctx, record.ID, models.VerificationKindEmailOTP); err != nil {
		log.Error("failed to delete prior pending OTPs for identity", slog.Any("error", err), slog.String("service", "SendOTP"))
		return errBuilder.Errorf("failed to complete action")
	}

	// Generate 6-digit OTP
	code, err := toolbox.SecureRandomOTP()
	if err != nil {
		log.Error("failed to generate secure random OTP", slog.Any("error", err), slog.String("service", "SendOTP"))
		return errBuilder.Errorf("failed to complete action")
	}

	// On development mode, it is a fixed code for testing purposes
	if s.devMode {
		code = "000000"
	}

	// Hash OTP code using HMAC-SHA256
	hashedCode, err := s.hmacHasher.Hash(code)
	if err != nil {
		log.Error("failed to hash OTP code", slog.Any("error", err), slog.String("service", "SendOTP"))
		return errBuilder.Errorf("failed to complete action")
	}

	verification := &models.Verification{
		ID:         toolbox.GenerateID(),
		IdentityID: record.ID,
		Kind:       models.VerificationKindEmailOTP,
		HashedCode: hashedCode,
		Attempts:   0,
		ExpiresAt:  now.Add(10 * time.Minute),
		CreatedAt:  now,
	}

	if err := s.verificationRepo.Create(ctx, verification); err != nil {
		log.Error("failed to create verification record", slog.Any("error", err), slog.String("service", "SendOTP"))
		return errBuilder.Errorf("failed to complete action")
	}

	if err := s.theMailer.SendOTPCode(ctx, record.Email, code); err != nil {
		log.Error("failed to send OTP code via email", slog.Any("error", err), slog.String("service", "SendOTP"))
		return errBuilder.Errorf("failed to complete action")
	}

	return nil
}

func (s *DefaultService) VerifyOTP(ctx context.Context, req *models.VerifyOTPRequest) (*models.SignInResponse, error) {
	log := logger.NewWithContext(ctx)

	log.Info("verifying OTP for email", slog.String("email", req.Email))

	return nil, nil
}
