package post

import (
	"context"
	"fmt"
	domain "reddit-clone/internal/domain/post"
)

func (r *Repository) Create(ctx context.Context, post domain.Post) (domain.Post, error) {
	query, args, err := psql.
		Insert(postsTable).
		Columns(authorColumn, titleColumn, bodyColumn, subredditNameColumn).
		Values(post.Author, post.Title, post.Body, post.SubredditName).
		Suffix(fmt.Sprintf("RETURNING %s, %s, %s, %s", idColumn, scoreColumn, createdAtColumn, updatedAtColumn)).
		ToSql()

	if err != nil {
		return domain.Post{}, fmt.Errorf("build insert query: %w", err)
	}

	row := r.pool.QueryRow(ctx, query, args...)
	if err = row.Scan(&post.Id, &post.Score, &post.CreatedAt, &post.UpdatedAt); err != nil {
		return domain.Post{}, fmt.Errorf("exec insert query: %w", err)
	}

	return post, nil
}
