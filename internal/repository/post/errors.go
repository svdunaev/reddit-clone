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
		case conflictErrorCode:
			return domain.ErrConflict
		case pgForeignKeyValidation:
			field := pgErr.ColumnName
			if field == "" {
				field = pgErr.ConstraintName
			}

			return &ValidationErr{domain.ValidationError{
				Field:  field,
				Reason: "referenced a missing row",
			}}
		}
	}

	return fmt.Errorf("pgx: %w", err)
}
