package models

import (
	"time"

	"github.com/uptrace/bun"
)

type IdentityState string

const (
	IdentityStateActive    IdentityState = "active"
	IdentityStateSuspended IdentityState = "suspended"
	IdentityStateBanned    IdentityState = "banned"
)

type Identity struct {
	bun.BaseModel `bun:"table:identities,alias:i"`

	ID              string        `bun:"id,pk,type:varchar(50)" json:"id"`
	Email           string        `bun:"email,type:varchar(255),notnull,default:''" json:"email"`
	FirstName       string        `bun:"first_name,type:varchar(255),notnull,default:''" json:"firstName"`
	LastName        string        `bun:"last_name,type:varchar(255),notnull,default:''" json:"lastName"`
	State           IdentityState `bun:"state,type:varchar(50),notnull,default:'active'" json:"state"`
	EmailVerifiedAt *time.Time    `bun:"email_verified_at,type:timestamptz" json:"emailVerifiedAt"`
	Observations    string        `bun:"observations,type:text,notnull,default:''" json:"observations"`
	CreatedAt       time.Time     `bun:"created_at,type:timestamptz,notnull,default:current_timestamp" json:"createdAt"`
	UpdatedAt       time.Time     `bun:"updated_at,type:timestamptz,notnull,default:current_timestamp" json:"updatedAt"`
}

type IdentityAccount struct {
	bun.BaseModel `bun:"table:identity_accounts,alias:ia"`

	ID           string    `bun:"id,pk,type:varchar(50)" json:"id"`
	IdentityID   string    `bun:"identity_id,type:varchar(50),notnull" json:"identityId"`
	Kind         string    `bun:"kind,type:varchar(50),notnull,default:''" json:"kind"`
	ProviderID   string    `bun:"provider_id,type:varchar(255),notnull,default:''" json:"providerId"`
	PasswordHash string    `bun:"password_hash,type:varchar(255),notnull,default:''" json:"passwordHash"`
	CreatedAt    time.Time `bun:"created_at,type:timestamptz,notnull,default:current_timestamp" json:"createdAt"`
}
