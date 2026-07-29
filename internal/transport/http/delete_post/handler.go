package delete_post

import (
	"net/http"
	"reddit-clone/internal/application/command/delete_post"
	"reddit-clone/internal/transport/http/respond"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	cmd DeletePostCommandHandler
}

func NewHandler(cmd DeletePostCommandHandler) *Handler {
	return &Handler{
		cmd: cmd,
	}
}

func (h *Handler) HandleDeletePost(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, IncorrectIdErrorCode, "invalid id: "+err.Error())
		return
	}

	cmd := delete_post.Command{
		Id: id,
	}

	err = h.cmd.Handle(r.Context(), cmd)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
