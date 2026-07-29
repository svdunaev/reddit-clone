package respond

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	domain "reddit-clone/internal/domain/post"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakeValidationErr struct {
	details []domain.ValidationError
}

func (e *fakeValidationErr) Error() string                              { return domain.ErrValidation.Error() }
func (e *fakeValidationErr) Unwrap() error                              { return domain.ErrValidation }
func (e *fakeValidationErr) ValidationErrors() []domain.ValidationError { return e.details }

func TestWriteDomainError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantCode    string
		wantDetails []domain.ValidationError
	}{
		{
			name:       "not found",
			err:        domain.ErrNotFound,
			wantStatus: 404,
			wantCode:   "not_found",
		},
		{
			name:       "conflict",
			err:        domain.ErrConflict,
			wantStatus: 409,
			wantCode:   "conflict",
		},
		{
			name:       "validation without details",
			err:        domain.ErrValidation,
			wantStatus: 400,
			wantCode:   "validation_error",
		},
		{
			name: "validation with details",
			err: &fakeValidationErr{
				details: []domain.ValidationError{
					{Field: "title", Reason: "too short"},
					{Field: "author", Reason: "empty"},
				},
			},
			wantStatus: 400,
			wantCode:   "validation_error",
			wantDetails: []domain.ValidationError{
				{Field: "title", Reason: "too short"},
				{Field: "author", Reason: "empty"},
			},
		},
		{
			name:       "wrapped not found",
			err:        errors.Join(domain.ErrNotFound),
			wantStatus: 404,
			wantCode:   "not_found",
		},
		{
			name:       "unmapped/unknown error",
			err:        errors.New("connection reset by peer"),
			wantStatus: 500,
			wantCode:   "internal_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()

			WriteDomainError(recorder, tt.err)

			assert.Equal(t, tt.wantStatus, recorder.Code)

			var resp HttpError
			err := json.NewDecoder(recorder.Body).Decode(&resp)
			assert.NoError(t, err)

			assert.Equal(t, tt.wantCode, resp.Error.Code)
			assert.Equal(t, tt.wantDetails, resp.Error.Details)
		})
	}
}
