package post

import (
	"context"
	domain "reddit-clone/internal/domain/post"
)

func (r *Repository) List(ctx context.Context) ([]domain.Post, error) {
	query, args, err := psql.Select(postsTableAllColumns...).
		From(postsTable).
		OrderBy(createdAtColumn + " DESC").
		ToSql()
	if err != nil {
		return nil, mapPgxErr(err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, mapPgxErr(err)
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
		return nil, mapPgxErr(err)
	}

	return posts, nil
}
