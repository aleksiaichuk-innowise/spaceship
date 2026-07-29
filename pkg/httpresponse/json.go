package httpresponse

import (
	"encoding/json"
	"net/http"

	"github.com/aleksiaichuk-innowise/spaceship/internal/transport/http/dto"
)

func WriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteError(w http.ResponseWriter, status int, code, message string, details map[string]string) {
	WriteJSON(w, status, dto.ErrorResponse{
		Error: dto.ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// ErrorResponse represents a generic error response used in Swagger documentation.
type ErrorResponse struct {
	Status  int    `json:"status" example:"400"`
	Error   string `json:"error" example:"BAD_REQUEST"`
	Message string `json:"message" example:"Invalid input payload"`
}

// SuccessResponse represents a generic success response used in Swagger documentation.
type SuccessResponse struct {
	Success bool `json:"success" example:"true"`
}
