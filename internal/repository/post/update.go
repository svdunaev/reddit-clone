package post

import (
	"context"
	"errors"
	"fmt"
	domain "reddit-clone/internal/domain/post"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) Update(ctx context.Context, id uuid.UUID, post domain.Post) (domain.Post, error) {
	query, args, err := psql.Update("posts").
		Set("title", post.Title).
		Set("body", post.Body).
		Set("updated_at", squirrel.Expr("now()")).
		Where(squirrel.Eq{"id": id}).
		Suffix("RETURNING id, title, author, body, subreddit_name, score, created_at, updated_at").
		ToSql()
	if err != nil {
		return domain.Post{}, fmt.Errorf("build update query: %w", err)
	}

	row := r.pool.QueryRow(ctx, query, args...)

	updated, err := scanRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Post{}, domain.ErrNotFound
		}
		return domain.Post{}, fmt.Errorf("exec update query: %w", err)
	}

	return updated, nil

}
