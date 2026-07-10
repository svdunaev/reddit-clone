package healthz

import "context"

type HealtzhQueryHandler interface {
	Handle(ctx context.Context) error
}
