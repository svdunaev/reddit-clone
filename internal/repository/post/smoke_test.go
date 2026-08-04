//go:build smoke

package post

import (
	"context"
	"os"
	"path/filepath"
	domain "reddit-clone/internal/domain/post"
	"reddit-clone/internal/infrastructure/postgres"
	"runtime"
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

func findProjectRoot() string {
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
}

func newSmokeRepo(t *testing.T) *Repository {
	t.Helper()

	_ = godotenv.Load(findProjectRoot() + "/.env")

	pool, err := postgres.NewPool(context.Background(), postgres.DSNFromEnv())
	require.NoError(t, err, "need to start Postgres (make db-up)")
	t.Cleanup(pool.Close)
	return New(pool)
}

func TestSmoke_Create(t *testing.T) {
	repo := newSmokeRepo(t)
	ctx := context.Background()

	p := domain.NewPost("smoke_author", "smoke title", "smoke body", "smoke_sub")
	res, err := repo.Create(ctx, *p)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, res.Id)
	t.Cleanup(func() { _ = repo.Delete(ctx, res.Id) })
}

func TestSmoke_CreateAndGet(t *testing.T) {
	repo := newSmokeRepo(t)
	ctx := context.Background()

	p := domain.NewPost("smoke_author", "smoke title", "smoke body", "smoke_sub")
	res, err := repo.Create(ctx, *p)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, res.Id)
	t.Cleanup(func() { _ = repo.Delete(ctx, res.Id) })

	got, err := repo.GetById(ctx, res.Id)
	require.NoError(t, err)
	assert.Equal(t, "smoke title", got.Title)
	assert.Equal(t, res.Id, got.Id)
	assert.False(t, got.CreatedAt.IsZero())
}

func TestSmoke_Get_NotFound(t *testing.T) {
	repo := newSmokeRepo(t)

	fakeId := uuid.New()

	_, err := repo.GetById(context.Background(), fakeId)
	require.Error(t, err)
	require.Equal(t, domain.ErrNotFound, err)
}
