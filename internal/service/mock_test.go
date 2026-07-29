package service

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
)

// mockSpaceshipRepo is a testify mock implementation of domain.SpaceshipRepository.
type mockSpaceshipRepo struct {
	mock.Mock
}

func (m *mockSpaceshipRepo) List(ctx context.Context, filter domain.SpaceshipFilter) ([]domain.Spaceship, int, error) {
	args := m.Called(ctx, filter)

	var ships []domain.Spaceship
	if v := args.Get(0); v != nil {
		ships = v.([]domain.Spaceship)
	}

	return ships, args.Int(1), args.Error(2)
}

func (m *mockSpaceshipRepo) FindByID(ctx context.Context, id int64) (*domain.Spaceship, error) {
	args := m.Called(ctx, id)

	var ship *domain.Spaceship
	if v := args.Get(0); v != nil {
		ship = v.(*domain.Spaceship)
	}

	return ship, args.Error(1)
}

func (m *mockSpaceshipRepo) Create(ctx context.Context, ship domain.Spaceship) (int64, error) {
	args := m.Called(ctx, ship)

	var id int64
	if v := args.Get(0); v != nil {
		id = v.(int64)
	}

	return id, args.Error(1)
}

func (m *mockSpaceshipRepo) Update(ctx context.Context, id int64, ship domain.Spaceship) error {
	args := m.Called(ctx, id, ship)
	return args.Error(0)
}

func (m *mockSpaceshipRepo) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// mockArmamentRepo is a testify mock implementation of domain.ArmamentRepository.
type mockArmamentRepo struct {
	mock.Mock
}

func (m *mockArmamentRepo) ListBySpaceshipID(ctx context.Context, spaceshipID int64) ([]domain.Armament, error) {
	args := m.Called(ctx, spaceshipID)

	var items []domain.Armament
	if v := args.Get(0); v != nil {
		items = v.([]domain.Armament)
	}

	return items, args.Error(1)
}

func (m *mockArmamentRepo) ReplaceForSpaceship(ctx context.Context, spaceshipID int64, items []domain.Armament) error {
	args := m.Called(ctx, spaceshipID, items)
	return args.Error(0)
}

func (m *mockArmamentRepo) DeleteBySpaceshipID(ctx context.Context, spaceshipID int64) error {
	args := m.Called(ctx, spaceshipID)
	return args.Error(0)
}

// mockUserRepo is a testify mock implementation of domain.UserRepository.
type mockUserRepo struct {
	mock.Mock
}

func (m *mockUserRepo) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	args := m.Called(ctx, username)

	var user *domain.User
	if v := args.Get(0); v != nil {
		user = v.(*domain.User)
	}

	return user, args.Error(1)
}

// mockRefreshTokenRepo is a testify mock implementation of domain.RefreshTokenRepository.
type mockRefreshTokenRepo struct {
	mock.Mock
}

func (m *mockRefreshTokenRepo) Create(ctx context.Context, token *domain.RefreshToken) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *mockRefreshTokenRepo) FindByToken(ctx context.Context, tokenStr string) (*domain.RefreshToken, error) {
	args := m.Called(ctx, tokenStr)

	var token *domain.RefreshToken
	if v := args.Get(0); v != nil {
		token = v.(*domain.RefreshToken)
	}

	return token, args.Error(1)
}

func (m *mockRefreshTokenRepo) Revoke(ctx context.Context, tokenStr string) error {
	args := m.Called(ctx, tokenStr)
	return args.Error(0)
}

func (m *mockRefreshTokenRepo) RevokeAllForUser(ctx context.Context, userID int64) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}
