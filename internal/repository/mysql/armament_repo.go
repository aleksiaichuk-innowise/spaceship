package mysql

import (
	"context"
	"fmt"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
	"github.com/jmoiron/sqlx"
)

// ArmamentRepository provides MySQL persistence for spaceship armaments.
type ArmamentRepository struct {
	db *sqlx.DB
}

func NewArmamentRepository(db *sqlx.DB) *ArmamentRepository {
	return &ArmamentRepository{db: db}
}

type armamentRow struct {
	ID          int64  `db:"id"`
	SpaceshipID int64  `db:"spaceship_id"`
	Title       string `db:"title"`
	Qty         int    `db:"qty"`
}

func (r armamentRow) toDomain() domain.Armament {
	return domain.Armament{
		ID:          r.ID,
		SpaceshipID: r.SpaceshipID,
		Title:       r.Title,
		Qty:         r.Qty,
	}
}

func (r *ArmamentRepository) ListBySpaceshipID(ctx context.Context, spaceshipID int64) ([]domain.Armament, error) {
	query, args, err := bindNamed(r.db,
		`SELECT id, spaceship_id, title, qty FROM armaments WHERE spaceship_id = :spaceship_id`,
		map[string]interface{}{"spaceship_id": spaceshipID},
	)
	if err != nil {
		return nil, err
	}

	var rows []armamentRow
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, fmt.Errorf("list armaments: %w", err)
	}

	result := make([]domain.Armament, 0, len(rows))
	for _, row := range rows {
		result = append(result, row.toDomain())
	}

	return result, nil
}

func (r *ArmamentRepository) ReplaceForSpaceship(ctx context.Context, spaceshipID int64, items []domain.Armament) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback() // no-op if committed

	_, err = tx.NamedExecContext(ctx,
		`DELETE FROM armaments WHERE spaceship_id = :spaceship_id`,
		map[string]interface{}{"spaceship_id": spaceshipID},
	)
	if err != nil {
		return fmt.Errorf("delete existing armaments: %w", err)
	}

	if len(items) > 0 {
		type armamentInsert struct {
			SpaceshipID int64  `db:"spaceship_id"`
			Title       string `db:"title"`
			Qty         int    `db:"qty"`
		}

		toInsert := make([]armamentInsert, 0, len(items))
		for _, item := range items {
			toInsert = append(toInsert, armamentInsert{
				SpaceshipID: spaceshipID,
				Title:       item.Title,
				Qty:         item.Qty,
			})
		}

		_, err := tx.NamedExecContext(ctx,
			`INSERT INTO armaments (spaceship_id, title, qty) VALUES (:spaceship_id, :title, :qty)`,
			toInsert,
		)
		if err != nil {
			return fmt.Errorf("insert armaments: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

func (r *ArmamentRepository) DeleteBySpaceshipID(ctx context.Context, spaceshipID int64) error {
	_, err := r.db.NamedExecContext(ctx,
		`DELETE FROM armaments WHERE spaceship_id = :spaceship_id`,
		map[string]interface{}{"spaceship_id": spaceshipID},
	)
	if err != nil {
		return fmt.Errorf("delete armaments: %w", err)
	}
	return nil
}
