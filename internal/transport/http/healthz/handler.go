package healthz

import (
	"net/http"
	"reddit-clone/internal/transport/http/respond"
)

type Handler struct {
	query HealtzhQueryHandler
}

func NewHandler(query HealtzhQueryHandler) *Handler {
	return &Handler{
		query: query,
	}
}

func (h *Handler) HandleHealthz(w http.ResponseWriter, r *http.Request) {
	if err := h.query.Handle(r.Context()); err != nil {
		respond.Error(w, http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
		return
	}

	w.WriteHeader(http.StatusOK)
}
