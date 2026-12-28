package mailer

import (
	"context"
	"log/slog"
	"sync"
)

type FakeMailer struct {
	mu sync.RWMutex
}

func NewFakeMailer() Mailer {
	return &FakeMailer{}
}

func (m *FakeMailer) SendOTPCode(ctx context.Context, _, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	slog.InfoContext(ctx, "FakeMailer: OTP code email sent")

	return nil
}

func (m *FakeMailer) SendInvitation(ctx context.Context, _, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	slog.InfoContext(ctx, "FakeMailer: Invitation email sent")

	return nil
}

func (m *FakeMailer) SendWelcomeNewOrganizationEmail(ctx context.Context, _, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	slog.InfoContext(ctx, "FakeMailer: Welcome email sent")

	return nil
}
