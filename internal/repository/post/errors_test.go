package post

import (
	"errors"
	domain "reddit-clone/internal/domain/post"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
)

func TestMapErrs_NotFound(t *testing.T) {
	got := mapPgxErr(pgx.ErrNoRows)

	assert.ErrorIs(t, got, domain.ErrNotFound)
}

func TestMapErrs_UniqueViolation(t *testing.T) {
	fakeErr := &pgconn.PgError{
		Code:           "23505",
		ConstraintName: "pg_slug_key",
		Message:        "duplicate key value violates unique constraint",
	}

	got := mapPgxErr(fakeErr)

	assert.ErrorIs(t, got, domain.ErrConflict)
}

func TestMapErrs_ForeignKeyViolation(t *testing.T) {
	fakeErr := &pgconn.PgError{
		Code:           "23503",
		ConstraintName: "fk_posts_author_id",
		Message:        "insert or update on table violates foreign key constraint",
	}

	got := mapPgxErr(fakeErr)

	assert.ErrorIs(t, got, domain.ErrValidation)

	var valErr *ValidationErr
	assert.ErrorAs(t, got, &valErr)
	assert.Equal(t, "fk_posts_author_id", valErr.Field)
	assert.NotEmpty(t, valErr.Reason)
}

func TestMapErrs_GenericError(t *testing.T) {
	fakeErr := errors.New("some fake generic error")

	got := mapPgxErr(fakeErr)

	assert.NotErrorIs(t, got, domain.ErrNotFound)
	assert.NotErrorIs(t, got, domain.ErrConflict)
	assert.NotErrorIs(t, got, domain.ErrValidation)
	assert.ErrorIs(t, got, fakeErr)
}
