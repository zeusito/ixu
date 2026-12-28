package pgsql

import (
	"context"
	"database/sql"
	"errors"

	"backend/platform/terrors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const repoDomain = "repository"

// toTerror parses SQL and PostgreSQL errors and wraps them into typed Terror values.
func toTerror(err error) error {
	if err == nil {
		return nil
	}

	if _, ok := terrors.AsTerror(err); ok {
		return err
	}

	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
		return terrors.ErrRecordNotFound().Domain(repoDomain).Wrap(err)
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return terrors.ErrRequestTimeout().Domain(repoDomain).Wrap(err)
	}

	if errors.Is(err, context.Canceled) {
		return terrors.ErrOperationFailed().Domain(repoDomain).Wrap(err)
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505", "23P01":
			return terrors.ErrDuplicateRecord().Domain(repoDomain).Wrap(err)
		case "23503":
			return terrors.ErrPreconditionFailed().Domain(repoDomain).Wrap(err)
		case "23502", "23514", "22P02":
			return terrors.ErrValidationFailed().Domain(repoDomain).Wrap(err)
		case "57014":
			return terrors.ErrRequestTimeout().Domain(repoDomain).Wrap(err)
		case "40001", "40P01":
			return terrors.ErrOperationFailed().Domain(repoDomain).Wrap(err)
		}
	}

	return terrors.ErrOperationFailed().Domain(repoDomain).Wrap(err)
}
