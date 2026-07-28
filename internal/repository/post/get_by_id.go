package post

import (
	"context"
	"errors"
	domain "reddit-clone/internal/domain/post"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetById(ctx context.Context, id uuid.UUID) (domain.Post, error) {
	query, args, err := psql.Select(postsTableAllColumns...).
		From(postsTable).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return domain.Post{}, mapPgxErr(err)
	}

	row := r.pool.QueryRow(ctx, query, args...)

	post, err := scanRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Post{}, mapPgxErr(err)
		}
		return domain.Post{}, mapPgxErr(err)
	}

	return post, nil
}
