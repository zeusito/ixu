package pgsql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"backend/platform/terrors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToTerror(t *testing.T) {
	t.Run("nil error returns nil", func(t *testing.T) {
		assert.NoError(t, toTerror(nil))
	})

	t.Run("existing terror is returned unchanged", func(t *testing.T) {
		orig := terrors.ErrDuplicateRecord().Domain("custom").Errorf("already exists")
		got := toTerror(orig)
		assert.Equal(t, orig, got)
	})

	tests := []struct {
		name     string
		err      error
		wantCode terrors.ErrCode
	}{
		{
			name:     "sql ErrNoRows",
			err:      sql.ErrNoRows,
			wantCode: terrors.ErrCodeRecordNotFound,
		},
		{
			name:     "wrapped pgx ErrNoRows",
			err:      fmt.Errorf("find identity: %w", pgx.ErrNoRows),
			wantCode: terrors.ErrCodeRecordNotFound,
		},
		{
			name:     "context deadline exceeded",
			err:      context.DeadlineExceeded,
			wantCode: terrors.ErrCodeRequestTimeout,
		},
		{
			name:     "context canceled",
			err:      context.Canceled,
			wantCode: terrors.ErrCodeOperationFailed,
		},
		{
			name:     "unique violation 23505",
			err:      fmt.Errorf("create identity: %w", &pgconn.PgError{Code: "23505", ConstraintName: "identities_email_key"}),
			wantCode: terrors.ErrCodeDuplicateRecord,
		},
		{
			name:     "exclusion violation 23P01",
			err:      &pgconn.PgError{Code: "23P01"},
			wantCode: terrors.ErrCodeDuplicateRecord,
		},
		{
			name:     "foreign key violation 23503",
			err:      &pgconn.PgError{Code: "23503"},
			wantCode: terrors.ErrCodePreconditionFailed,
		},
		{
			name:     "not null violation 23502",
			err:      &pgconn.PgError{Code: "23502"},
			wantCode: terrors.ErrCodeValidationFailed,
		},
		{
			name:     "check violation 23514",
			err:      &pgconn.PgError{Code: "23514"},
			wantCode: terrors.ErrCodeValidationFailed,
		},
		{
			name:     "invalid text representation 22P02",
			err:      &pgconn.PgError{Code: "22P02"},
			wantCode: terrors.ErrCodeValidationFailed,
		},
		{
			name:     "query canceled 57014",
			err:      &pgconn.PgError{Code: "57014"},
			wantCode: terrors.ErrCodeRequestTimeout,
		},
		{
			name:     "serialization failure 40001",
			err:      &pgconn.PgError{Code: "40001"},
			wantCode: terrors.ErrCodeOperationFailed,
		},
		{
			name:     "deadlock detected 40P01",
			err:      &pgconn.PgError{Code: "40P01"},
			wantCode: terrors.ErrCodeOperationFailed,
		},
		{
			name:     "unmapped pg error",
			err:      &pgconn.PgError{Code: "42601"},
			wantCode: terrors.ErrCodeOperationFailed,
		},
		{
			name:     "generic error",
			err:      errors.New("connection refused"),
			wantCode: terrors.ErrCodeOperationFailed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := toTerror(tc.err)
			require.Error(t, got)

			terror, ok := terrors.AsTerror(got)
			require.True(t, ok, "expected error to be a terrors.Terror")
			assert.Equal(t, tc.wantCode, terror.Code())
			assert.Equal(t, repoDomain, terror.Domain())
			assert.ErrorIs(t, got, tc.err)
		})
	}
}
