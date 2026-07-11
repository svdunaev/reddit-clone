package healthz

import "context"

type PostgresPool interface {
	Ping(ctx context.Context) error
}
