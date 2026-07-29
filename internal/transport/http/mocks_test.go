package http

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
)

// mockSpaceshipService is a hand-written testify mock implementing SpaceshipServicer.
type mockSpaceshipService struct {
	mock.Mock
}

func (m *mockSpaceshipService) List(ctx context.Context, filter domain.SpaceshipFilter) ([]domain.Spaceship, int, error) {
	args := m.Called(ctx, filter)

	var ships []domain.Spaceship
	if v := args.Get(0); v != nil {
		ships = v.([]domain.Spaceship)
	}

	return ships, args.Int(1), args.Error(2)
}

func (m *mockSpaceshipService) Get(ctx context.Context, id int64) (*domain.Spaceship, error) {
	args := m.Called(ctx, id)

	var ship *domain.Spaceship
	if v := args.Get(0); v != nil {
		ship = v.(*domain.Spaceship)
	}

	return ship, args.Error(1)
}

func (m *mockSpaceshipService) Create(ctx context.Context, ship *domain.Spaceship) (int64, error) {
	args := m.Called(ctx, ship)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockSpaceshipService) Update(ctx context.Context, id int64, ship *domain.Spaceship) error {
	args := m.Called(ctx, id, ship)
	return args.Error(0)
}

func (m *mockSpaceshipService) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// mockAuthService is a hand-written testify mock implementing AuthServicer.
type mockAuthService struct {
	mock.Mock
}

func (m *mockAuthService) Login(ctx context.Context, username, password string) (string, string, error) {
	args := m.Called(ctx, username, password)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *mockAuthService) Refresh(ctx context.Context, refreshToken string) (string, string, error) {
	args := m.Called(ctx, refreshToken)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *mockAuthService) Logout(ctx context.Context, refreshToken string) error {
	args := m.Called(ctx, refreshToken)
	return args.Error(0)
}
