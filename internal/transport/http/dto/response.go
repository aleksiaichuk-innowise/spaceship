package dto

import "github.com/aleksiaichuk-innowise/spaceship/internal/domain"

// SpaceshipListItem represents a spaceship in a paginated list response.
type SpaceshipListItem struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// SpaceshipDetail represents the full details of a single spaceship.
type SpaceshipDetail struct {
	ID       int64              `json:"id"`
	Name     string             `json:"name"`
	Class    string             `json:"class"`
	Crew     int                `json:"crew"`
	Image    string             `json:"image"`
	Value    float64            `json:"value"`
	Status   string             `json:"status"`
	Armament []ArmamentResponse `json:"armament"`
}

// ArmamentResponse represents an armament entry in a spaceship response.
type ArmamentResponse struct {
	Title string `json:"title"`
	Qty   int    `json:"qty"`
}

// ListResponse is a generic paginated list response.
type ListResponse struct {
	Data []SpaceshipListItem `json:"data"`
	Meta PaginationMeta      `json:"meta"`
}

// PaginationMeta contains pagination information for list responses.
type PaginationMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// SuccessResponse indicates whether an operation completed successfully.
type SuccessResponse struct {
	Success bool `json:"success"`
}

// ErrorResponse wraps a single error body returned by the API.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody contains the details of an API error response.
type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// LoginResponse is returned on successful authentication.
type LoginResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

func NewSpaceshipListItem(s domain.Spaceship) SpaceshipListItem {
	return SpaceshipListItem{
		ID:     s.ID,
		Name:   s.Name,
		Status: string(s.Status),
	}
}

func NewSpaceshipDetail(s domain.Spaceship) SpaceshipDetail {
	armament := make([]ArmamentResponse, 0, len(s.Armament))
	for _, a := range s.Armament {
		armament = append(armament, ArmamentResponse{
			Title: a.Title,
			Qty:   a.Qty,
		})
	}

	return SpaceshipDetail{
		ID:       s.ID,
		Name:     s.Name,
		Class:    s.Class,
		Crew:     s.Crew,
		Image:    s.Image,
		Value:    s.Value,
		Status:   string(s.Status),
		Armament: armament,
	}
}
