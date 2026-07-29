package mysql

import (
	"database/sql"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
)

type spaceshipRow struct {
	ID        int64          `db:"id"`
	Name      string         `db:"name"`
	Class     string         `db:"class"`
	Crew      int            `db:"crew"`
	Image     sql.NullString `db:"image"`
	Value     float64        `db:"value"`
	Status    string         `db:"status"`
	CreatedAt string         `db:"created_at"`
	UpdatedAt string         `db:"updated_at"`
}

func (r spaceshipRow) toDomain() domain.Spaceship {
	return domain.Spaceship{
		ID:     r.ID,
		Name:   r.Name,
		Class:  r.Class,
		Crew:   r.Crew,
		Image:  r.Image.String,
		Value:  r.Value,
		Status: domain.Status(r.Status),
	}
}
