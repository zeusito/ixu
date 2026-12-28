package models

import (
	"context"
)

type ctxKeyAuthClaims int

const (
	PrincipalClaimsKey ctxKeyAuthClaims = 1
)

// PrincipalClaims encapsulates the authenticated identity and platform-level flags.
type PrincipalClaims struct {
	IsAuthenticated   bool   `json:"isAuthenticated"`
	SessionID         string `json:"sessionId"`
	IdentityID        string `json:"identityId"`
	OrganizationID    string `json:"organizationId"`
	OrganizationName  string `json:"organizationName"`
	OrganizationSlug  string `json:"organizationSlug"`
	Role              string `json:"role"`
	Email             string `json:"email"`
	FullName          string `json:"fullName"`
	IsManagementAdmin bool   `json:"isManagementAdmin"`
}

func (c *PrincipalClaims) ToPublicClaims() PublicPrincipalClaims {
	return PublicPrincipalClaims{
		IsAuthenticated:   c.IsAuthenticated,
		Email:             c.Email,
		FullName:          c.FullName,
		OrgName:           c.OrganizationName,
		OrgSlug:           c.OrganizationSlug,
		OrgRole:           c.Role,
		IsManagementAdmin: c.IsManagementAdmin,
	}
}

// PublicPrincipalClaims is the set of claims that are safe to be exposed to clients.
type PublicPrincipalClaims struct {
	IsAuthenticated   bool   `json:"isAuthenticated"`
	Email             string `json:"email"`
	FullName          string `json:"fullName"`
	OrgName           string `json:"orgName"`
	OrgSlug           string `json:"orgSlug"`
	OrgRole           string `json:"orgRole"`
	IsManagementAdmin bool   `json:"isManagementAdmin"`
}

// ExtractClaimsFromContext retrieves the PrincipalClaims stored in the context.
func ExtractClaimsFromContext(ctx context.Context) PrincipalClaims {
	if ctx != nil {
		if claims, ok := ctx.Value(PrincipalClaimsKey).(PrincipalClaims); ok {
			return claims
		}
	}

	return PrincipalClaims{IsAuthenticated: false}
}

// AddClaimsToContext stores the PrincipalClaims in the provided context.
func AddClaimsToContext(ctx context.Context, claims PrincipalClaims) context.Context {
	return context.WithValue(ctx, PrincipalClaimsKey, claims)
}
