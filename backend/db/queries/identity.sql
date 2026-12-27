-- name: CreateIdentity :exec
INSERT INTO identities (id, email, first_name, last_name, state, email_verified_at, observations, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: FindIdentityByIDOrEmail :one
SELECT id, email, first_name, last_name, state, email_verified_at, observations, created_at, updated_at
FROM identities
WHERE id = $1 OR lower(email) = $2
LIMIT 1;

-- name: UpdateIdentityEmailVerifiedAt :exec
UPDATE identities
SET email_verified_at = $2, updated_at = $3
WHERE id = $1;

