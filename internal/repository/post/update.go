package post

import (
	"context"
	"errors"
	"fmt"
	domain "reddit-clone/internal/domain/post"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) Update(ctx context.Context, id uuid.UUID, post domain.Post) (domain.Post, error) {
	updateData := map[string]any{
		titleColumn:     post.Title,
		bodyColumn:      post.Body,
		updatedAtColumn: squirrel.Expr("now()"),
	}

	query, args, err := psql.Update(postsTable).
		SetMap(updateData).
		Where(squirrel.Eq{"id": id}).
		Suffix("RETURNING " + strings.Join(postsTableAllColumns, ", ")).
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
