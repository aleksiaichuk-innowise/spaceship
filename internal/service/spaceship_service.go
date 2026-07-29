package service

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
	mysqlrepo "github.com/aleksiaichuk-innowise/spaceship/internal/repository/mysql"
)

// ErrSpaceshipNotFound is returned when a requested spaceship does not exist.
var ErrSpaceshipNotFound = errors.New("spaceship not found")

// SpaceshipService implements business logic for managing spaceships.
type SpaceshipService struct {
	spaceshipRepo domain.SpaceshipRepository
	armamentRepo  domain.ArmamentRepository
}

func NewSpaceshipService(spaceshipRepo domain.SpaceshipRepository, armamentRepo domain.ArmamentRepository) *SpaceshipService {
	return &SpaceshipService{
		spaceshipRepo: spaceshipRepo,
		armamentRepo:  armamentRepo,
	}
}

func (s *SpaceshipService) List(ctx context.Context, filter domain.SpaceshipFilter) ([]domain.Spaceship, int, error) {
	ships, total, err := s.spaceshipRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list spaceships: %w", err)
	}
	return ships, total, nil
}

func (s *SpaceshipService) Get(ctx context.Context, id int64) (*domain.Spaceship, error) {
	ship, err := s.spaceshipRepo.FindByID(ctx, id)
	if errors.Is(err, mysqlrepo.ErrNotFound) {
		return nil, ErrSpaceshipNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get spaceship service: %w", err)
	}

	armaments, err := s.armamentRepo.ListBySpaceshipID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get armaments service: %w", err)
	}
	ship.Armament = armaments

	return ship, nil
}

func (s *SpaceshipService) Create(ctx context.Context, ship *domain.Spaceship) (int64, error) {
	if !slices.Contains(domain.AllowedStatuses, ship.Status) {
		return 0, fmt.Errorf("spaceship status %s is not allowed", ship.Status)
	}

	id, err := s.spaceshipRepo.Create(ctx, *ship)
	if err != nil {
		return 0, fmt.Errorf("create spaceship service: %w", err)
	}

	if len(ship.Armament) > 0 {
		if err := s.armamentRepo.ReplaceForSpaceship(ctx, id, ship.Armament); err != nil {
			return 0, fmt.Errorf("create armaments service: %w", err)
		}
	}

	return id, nil
}

func (s *SpaceshipService) Update(ctx context.Context, id int64, ship *domain.Spaceship) error {
	if !slices.Contains(domain.AllowedStatuses, ship.Status) {
		return fmt.Errorf("spaceship status %s is not allowed", ship.Status)
	}
	err := s.spaceshipRepo.Update(ctx, id, *ship)
	if errors.Is(err, mysqlrepo.ErrNotFound) {
		return ErrSpaceshipNotFound
	}
	if err != nil {
		return fmt.Errorf("update spaceship service: %w", err)
	}

	if err := s.armamentRepo.ReplaceForSpaceship(ctx, id, ship.Armament); err != nil {
		return fmt.Errorf("update armaments service: %w", err)
	}

	return nil
}

func (s *SpaceshipService) Delete(ctx context.Context, id int64) error {
	err := s.spaceshipRepo.Delete(ctx, id)
	if errors.Is(err, mysqlrepo.ErrNotFound) {
		return ErrSpaceshipNotFound
	}
	if err != nil {
		return fmt.Errorf("delete spaceship service: %w", err)
	}

	return nil
}
