package mailer

import (
	"context"
)

type Mailer interface {
	SendOTPCode(ctx context.Context, email, code string) error
	SendInvitation(ctx context.Context, email, kind string) error
	SendWelcomeNewOrganizationEmail(ctx context.Context, email, orgName string) error
}
