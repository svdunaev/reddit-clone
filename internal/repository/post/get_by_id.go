package post

import (
	"context"
	"errors"
	"fmt"
	domain "reddit-clone/internal/domain/post"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetById(ctx context.Context, id uuid.UUID) (domain.Post, error) {
	query, args, err := psql.Select("id", "author", "title", "body", "subreddit_name", "score", "created_at", "updated_at").
		From("posts").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return domain.Post{}, fmt.Errorf("build select query: %w", err)
	}

	row := r.pool.QueryRow(ctx, query, args...)

	post, err := scanRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Post{}, domain.ErrNotFound
		}
		return domain.Post{}, fmt.Errorf("get post by id: %w", err)
	}

	return post, nil
}
