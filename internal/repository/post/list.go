package post

import (
	"context"
	"fmt"
	domain "reddit-clone/internal/domain/post"
)

func (r *Repository) List(ctx context.Context) ([]domain.Post, error) {
	query, args, err := psql.Select("id", "author", "title", "body", "subreddit_name", "score", "created_at", "updated_at").
		From("posts").
		OrderBy("created_at DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query list all: %w", err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("exec select query: %w", err)
	}
	defer rows.Close()

	var posts []domain.Post
	for rows.Next() {
		post, err := scanRow(rows)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}

	return posts, nil
}
