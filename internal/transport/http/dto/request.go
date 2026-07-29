package dto

import "github.com/aleksiaichuk-innowise/spaceship/internal/domain"

// ArmamentRequest represents an armament entry in a spaceship request payload.
type ArmamentRequest struct {
	Title string `json:"title" validate:"required,max=255"`
	Qty   int    `json:"qty" validate:"gte=0"`
}

// CreateSpaceshipRequest represents the payload for creating a new spaceship.
type CreateSpaceshipRequest struct {
	Name     string            `json:"name" validate:"required,max=255"`
	Class    string            `json:"class" validate:"required,max=255"`
	Crew     int               `json:"crew" validate:"gte=0"`
	Image    string            `json:"image" validate:"omitempty,url"`
	Value    float64           `json:"value" validate:"gte=0"`
	Status   string            `json:"status" validate:"required,oneof=operational damaged destroyed under_repair"`
	Armament []ArmamentRequest `json:"armament" validate:"dive"`
}

// UpdateSpaceshipRequest represents the payload for updating an existing spaceship.
type UpdateSpaceshipRequest struct {
	Name     string            `json:"name" validate:"required,max=255"`
	Class    string            `json:"class" validate:"required,max=255"`
	Crew     int               `json:"crew" validate:"gte=0"`
	Image    string            `json:"image" validate:"omitempty,url"`
	Value    float64           `json:"value" validate:"gte=0"`
	Status   string            `json:"status" validate:"required,oneof=operational damaged destroyed under_repair"`
	Armament []ArmamentRequest `json:"armament" validate:"dive"`
}

func (r CreateSpaceshipRequest) ToDomain() *domain.Spaceship {
	return &domain.Spaceship{
		Name:     r.Name,
		Class:    r.Class,
		Crew:     r.Crew,
		Image:    r.Image,
		Value:    r.Value,
		Status:   domain.Status(r.Status),
		Armament: toDomainArmament(r.Armament),
	}
}

func (r UpdateSpaceshipRequest) ToDomain() *domain.Spaceship {
	return &domain.Spaceship{
		Name:     r.Name,
		Class:    r.Class,
		Crew:     r.Crew,
		Image:    r.Image,
		Value:    r.Value,
		Status:   domain.Status(r.Status),
		Armament: toDomainArmament(r.Armament),
	}
}

func toDomainArmament(items []ArmamentRequest) []domain.Armament {
	result := make([]domain.Armament, 0, len(items))
	for _, item := range items {
		result = append(result, domain.Armament{
			Title: item.Title,
			Qty:   item.Qty,
		})
	}
	return result
}

// LoginRequest represents the payload for user authentication.
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// RefreshRequest represents the payload for refreshing an access token.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// LogoutRequest represents the payload for revoking a refresh token.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}
