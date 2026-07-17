package post

import (
	"fmt"
	domain "reddit-clone/internal/domain/post"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var psql = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}

func scanRow(row pgx.Row) (domain.Post, error) {
	var p domain.Post

	err := row.Scan(&p.Id, &p.Author, &p.Title, &p.Body, &p.SubredditName, &p.Score, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return domain.Post{}, fmt.Errorf("scan post: %w", err)
	}

	return p, nil
}
