package post

import (
	"errors"
	"fmt"
	domain "reddit-clone/internal/domain/post"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type ValidationErr struct {
	domain.ValidationError
}

func (e *ValidationErr) Error() string { return e.Reason }
func (e *ValidationErr) Unwrap() error { return domain.ErrValidation }

func mapPgxErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrConflict
		case "23503":
			return &ValidationErr{domain.ValidationError{
				Field:  pgErr.ConstraintName,
				Reason: "referenced record does not exist",
			}}
		}
	}

	return fmt.Errorf("pgx: %w", err)
}
