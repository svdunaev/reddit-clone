package healthz

import (
	"context"
	"fmt"
	"time"
)

type Handler struct {
	pool PostgresPool
}

func NewHandler(pool PostgresPool) *Handler {
	return &Handler{
		pool: pool,
	}
}

func (h *Handler) Handle(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := h.pool.Ping(ctx); err != nil {
		return fmt.Errorf("db pool ping: %w", err)
	}

	return nil
}
