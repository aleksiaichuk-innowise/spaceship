package http

import (
	"context"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
)

// SpaceshipServicer defines the service-layer behavior SpaceshipHandler
// depends on. Implemented by *service.SpaceshipService in production,
// and by a mock in tests.
type SpaceshipServicer interface {
	List(ctx context.Context, filter domain.SpaceshipFilter) ([]domain.Spaceship, int, error)
	Get(ctx context.Context, id int64) (*domain.Spaceship, error)
	Create(ctx context.Context, ship *domain.Spaceship) (int64, error)
	Update(ctx context.Context, id int64, ship *domain.Spaceship) error
	Delete(ctx context.Context, id int64) error
}

// AuthServicer defines the auth-layer behavior AuthHandler depends on.
type AuthServicer interface {
	Login(ctx context.Context, username, password string) (accessToken, refreshToken string, err error)
	Refresh(ctx context.Context, refreshToken string) (accessToken, newRefreshToken string, err error)
	Logout(ctx context.Context, refreshToken string) error
}
