package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"reddit-clone/internal/application"
	createPostCommand "reddit-clone/internal/application/command/create_post"
	deletePostCommand "reddit-clone/internal/application/command/delete_post"
	updatePostCommand "reddit-clone/internal/application/command/update_post"
	getPostQuery "reddit-clone/internal/application/query/get_post"
	healtzhQuery "reddit-clone/internal/application/query/healthz"
	listPostsQuery "reddit-clone/internal/application/query/list_posts"
	"reddit-clone/internal/infrastructure/postgres"
	"reddit-clone/internal/logger"
	"reddit-clone/internal/repository/post"
	httptransport "reddit-clone/internal/transport/http"
	createPostHTTP "reddit-clone/internal/transport/http/create_post"
	deletePostHttp "reddit-clone/internal/transport/http/delete_post"
	getPostHttp "reddit-clone/internal/transport/http/get_post"
	healthzHttp "reddit-clone/internal/transport/http/healthz"
	listPostsHttp "reddit-clone/internal/transport/http/list_posts"
	updatePostHttp "reddit-clone/internal/transport/http/update_post"
	"syscall"

	"github.com/joho/godotenv"
)

type App struct {
	log                   *slog.Logger
	repo                  *post.Repository
	createPostHandlerHTTP *createPostHTTP.Handler
	getPostHandlerHttp    *getPostHttp.Handler
	listPostsHandlerHttp  *listPostsHttp.Handler
	updatePostHandlerHttp *updatePostHttp.Handler
	deletePostHandlerHttp *deletePostHttp.Handler
	healthzHttp           *healthzHttp.Handler

	cleanup func()
}

func NewApp(ctx context.Context) (*App, error) {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("No .env file, using system default values")
	}

	cfg, err := application.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("config %w", err)
	}

	logger := logger.New(cfg.Level)

	dsn := postgres.DSN(cfg.DB_HOST, cfg.DB_PORT, cfg.DB_NAME, cfg.DB_USER, cfg.DB_PASSWORD, cfg.DB_SSLMODE)

	if os.Getenv("MIGRATE_ON_START") == "true" {
		if err := postgres.Migrate(dsn); err != nil {
			return nil, fmt.Errorf("migrate: %w", err)
		}
	}

	pool, err := postgres.NewPool(ctx, dsn, cfg.DB_MAXCONNS, cfg.DB_MINCONNS, cfg.DB_CONNLIFETIME)
	if err != nil {
		return nil, fmt.Errorf("db pool: %w", err)
	}

	var (
		_ createPostCommand.PostRepository = (*post.Repository)(nil)
		_ listPostsQuery.PostRepository    = (*post.Repository)(nil)
		_ getPostQuery.PostRepository      = (*post.Repository)(nil)
		_ deletePostCommand.PostRepository = (*post.Repository)(nil)
		_ updatePostCommand.PostRepository = (*post.Repository)(nil)
	)

	// repoInMem := post.NewInMem(clock.RealClock{})
	repoPgx := post.New(pool)

	healtzhQuery := healtzhQuery.NewHandler(pool)
	healtzhHttp := healthzHttp.NewHandler(healtzhQuery)

	createPostCommand := createPostCommand.NewHandler(repoPgx)
	createPostHTTP := createPostHTTP.NewHandler(createPostCommand)

	getPostQuery := getPostQuery.NewHandler(repoPgx)
	getPostHttp := getPostHttp.NewHandler(getPostQuery)

	listPostsQuery := listPostsQuery.NewHandler(repoPgx)
	listPostsHttp := listPostsHttp.NewHandler(listPostsQuery)

	updatePostCommand := updatePostCommand.NewHandler(repoPgx)
	updatePostHttp := updatePostHttp.NewHandler(updatePostCommand)

	deletePostCommand := deletePostCommand.NewHandler(repoPgx)
	deletePostHttp := deletePostHttp.NewHandler(deletePostCommand)

	return &App{
		log:                   logger,
		repo:                  repoPgx,
		createPostHandlerHTTP: createPostHTTP,
		getPostHandlerHttp:    getPostHttp,
		listPostsHandlerHttp:  listPostsHttp,
		updatePostHandlerHttp: updatePostHttp,
		deletePostHandlerHttp: deletePostHttp,
		healthzHttp:           healtzhHttp,

		cleanup: func() {
			logger.Info("closing db pool")
			pool.Close()
		},
	}, nil
}

func (a *App) Close() error {
	if a.cleanup != nil {
		a.cleanup()
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app, err := NewApp(ctx)
	if err != nil {
		return err
	}
	defer app.Close()

	// хендлеры передаются из App в роутер
	router := httptransport.New(
		app.log,
		app.createPostHandlerHTTP,
		app.getPostHandlerHttp,
		app.listPostsHandlerHttp,
		app.updatePostHandlerHttp,
		app.deletePostHandlerHttp,
		app.healthzHttp,
	)
	return router.Run(ctx, ":8080") // bind/start + graceful — внутри транспорта
}
