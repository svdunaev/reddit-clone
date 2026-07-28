package post

import (
	"context"
	domain "reddit-clone/internal/domain/post"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	query, args, err := psql.Delete(postsTable).
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return mapPgxErr(err)
	}

	cmdTag, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return mapPgxErr(err)
	}

	if cmdTag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}
