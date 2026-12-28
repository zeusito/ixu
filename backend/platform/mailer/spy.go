package mailer

import (
	"context"
	"sync"
)

// SpyMailer is a mailer that is used for testing purposes. Don't use it in production.
type SpyMailer struct {
	mu          sync.Mutex
	lastCode    string
	lastWelcome map[string]string
}

func NewSpyMailer() *SpyMailer {
	return &SpyMailer{
		lastWelcome: make(map[string]string),
	}
}

func (s *SpyMailer) SendOTPCode(_ context.Context, _, code string) error {
	s.mu.Lock()
	s.lastCode = code
	s.mu.Unlock()
	return nil
}

func (s *SpyMailer) SendInvitation(_ context.Context, _, _ string) error {
	return nil
}

func (s *SpyMailer) SendWelcomeNewOrganizationEmail(_ context.Context, email, orgName string) error {
	s.mu.Lock()
	if s.lastWelcome == nil {
		s.lastWelcome = make(map[string]string)
	}
	s.lastWelcome[email] = orgName
	s.mu.Unlock()
	return nil
}

func (s *SpyMailer) LastCode() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastCode
}
