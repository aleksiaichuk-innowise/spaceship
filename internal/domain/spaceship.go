package domain

import "context"

// Status represents the operational state of a spaceship.
type Status string

const (
	StatusOperational Status = "operational"
	StatusDamaged     Status = "damaged"
	StatusDestroyed   Status = "destroyed"
	StatusUnderRepair Status = "under_repair"
)

var AllowedStatuses = []Status{
	StatusOperational,
	StatusDamaged,
	StatusDestroyed,
	StatusUnderRepair,
}

// Spaceship represents an imperial spacecraft and its installed armaments.
type Spaceship struct {
	ID       int64
	Name     string
	Class    string
	Crew     int
	Image    string
	Value    float64
	Status   Status
	Armament []Armament
}

// SpaceshipFilter contains query parameters for listing spaceships.
type SpaceshipFilter struct {
	Name    string
	Class   string
	Status  string
	Page    int
	PerPage int
}

// SpaceshipRepository defines persistence operations for spaceships.
type SpaceshipRepository interface {
	List(ctx context.Context, filter SpaceshipFilter) ([]Spaceship, int, error)
	FindByID(ctx context.Context, id int64) (*Spaceship, error)
	Create(ctx context.Context, s Spaceship) (int64, error)
	Update(ctx context.Context, id int64, s Spaceship) error
	Delete(ctx context.Context, id int64) error
}
