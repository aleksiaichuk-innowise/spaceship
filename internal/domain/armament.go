package domain

import "context"

// Armament represents a single weapon system installed on a spaceship.
type Armament struct {
	ID          int64
	SpaceshipID int64
	Title       string
	Qty         int
}

// ArmamentRepository defines persistence operations for spaceship armaments.
type ArmamentRepository interface {
	ListBySpaceshipID(ctx context.Context, spaceshipID int64) ([]Armament, error)
	ReplaceForSpaceship(ctx context.Context, spaceshipID int64, items []Armament) error
	DeleteBySpaceshipID(ctx context.Context, spaceshipID int64) error
}
