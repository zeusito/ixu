package models

import (
	"time"

	"github.com/uptrace/bun"
)

type VerificationKind string

const (
	VerificationKindEmailOTP VerificationKind = "email_otp"
)

type Verification struct {
	bun.BaseModel `bun:"table:verifications,alias:v"`

	ID         string           `bun:"id,pk,type:varchar(100)" json:"id"`
	IdentityID string           `bun:"identity_id,type:varchar(50),notnull" json:"identityId"`
	Kind       VerificationKind `bun:"kind,type:varchar(50),notnull,default:''" json:"kind"`
	HashedCode string           `bun:"hashed_code,type:varchar(255),notnull,default:''" json:"hashedCode"`
	Attempts   int              `bun:"attempts,type:int,notnull,default:0" json:"attempts"`
	ExpiresAt  time.Time        `bun:"expires_at,type:timestamptz,notnull,default:current_timestamp" json:"expiresAt"`
	CreatedAt  time.Time        `bun:"created_at,type:timestamptz,notnull,default:current_timestamp" json:"createdAt"`
}
