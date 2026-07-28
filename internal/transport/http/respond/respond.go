package respond

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	domain "reddit-clone/internal/domain/post"
	"time"

	"github.com/google/uuid"
)

type Post struct {
	Id            uuid.UUID `json:"id,omitempty"`
	Author        string    `json:"author"`
	Title         string    `json:"title"`
	Body          string    `json:"body"`
	SubredditName string    `json:"subreddit_name"`
	Score         int64     `json:"score,omitempty"`
	CreatedAt     time.Time `json:"created_at,omitempty"`
	UpdatedAt     time.Time `json:"updated_at,omitempty"`
}

type Errors struct {
	Code    string                   `json:"code,omitempty"`
	Details []domain.ValidationError `json:"details,omitempty"`
}

type HttpError struct {
	Error Errors `json:"error"`
}

func FromPost(p *domain.Post) Post {
	return Post{
		Id: p.Id, Author: p.Author, Title: p.Title, Body: p.Body,
		SubredditName: p.SubredditName, Score: p.Score,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func Error(w http.ResponseWriter, status int, code, msg string) {
	JSON(w, status, HttpError{Error: Errors{Code: code}})
	_ = msg
}

func ValidationFailed(w http.ResponseWriter, code string, details []domain.ValidationError) {
	JSON(w, http.StatusBadRequest, HttpError{Error: Errors{Code: code, Details: details}})
}

type validationDetailer interface {
	ValidationErrors() []domain.ValidationError
}

func WriteDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		Error(w, http.StatusNotFound, "not_found", err.Error())

	case errors.Is(err, domain.ErrConflict):
		Error(w, http.StatusConflict, "conflict", err.Error())

	case errors.Is(err, domain.ErrValidation):
		var details []domain.ValidationError
		var vd validationDetailer
		if errors.As(err, &vd) {
			details = vd.ValidationErrors()
		}
		ValidationFailed(w, "validation_error", details)

	default:
		log.Printf("unhandled error: %v", err)
		Error(w, http.StatusInternalServerError, "internal_error", err.Error())
	}
}
