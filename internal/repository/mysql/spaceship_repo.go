package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
	"github.com/jmoiron/sqlx"
)

// ErrNotFound is returned when a requested spaceship is not found in the database.
var ErrNotFound = errors.New("spaceship not found")

// SpaceshipRepository provides MySQL persistence for spaceships.
type SpaceshipRepository struct {
	db *sqlx.DB
}

func NewSpaceshipRepository(db *sqlx.DB) *SpaceshipRepository {
	return &SpaceshipRepository{db: db}
}

func (r *SpaceshipRepository) List(ctx context.Context, filter domain.SpaceshipFilter) ([]domain.Spaceship, int, error) {
	var conditions []string

	params := map[string]interface{}{}

	if filter.Name != "" {
		conditions = append(conditions, "name like :name")
		params["name"] = "%" + filter.Name + "%"
	}
	if filter.Class != "" {
		conditions = append(conditions, "class = :class")
		params["class"] = filter.Class
	}
	if filter.Status != "" {
		conditions = append(conditions, "status = :status")
		params["status"] = filter.Status
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	total, err := r.countList(ctx, whereClause, params)
	if err != nil {
		return nil, 0, err
	}

	page, perPage := normalizePagination(filter.Page, filter.PerPage)
	params["limit"] = perPage
	params["offset"] = (page - 1) * perPage

	query := fmt.Sprintf(
		`SELECT id, name, class, crew, image, value, status, created_at, updated_at
		 FROM spaceships %s
		 ORDER BY id ASC
		 LIMIT :limit OFFSET :offset`, whereClause,
	)

	boundQuery, args, err := bindNamed(r.db, query, params)
	if err != nil {
		return nil, 0, err
	}

	var rows []spaceshipRow
	if err := r.db.SelectContext(ctx, &rows, boundQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("list spaceships: %w", err)
	}

	result := make([]domain.Spaceship, 0, len(rows))
	for _, row := range rows {
		result = append(result, row.toDomain())
	}

	return result, total, nil
}

func (r *SpaceshipRepository) FindByID(ctx context.Context, id int64) (*domain.Spaceship, error) {
	q := `SELECT id, name, class, crew, image, value, status, created_at, updated_at
			FROM spaceships WHERE id = ?`

	var row spaceshipRow
	err := r.db.GetContext(ctx, &row, q, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find spaceship: %w", err)
	}

	s := row.toDomain()
	return &s, nil

}

func (r *SpaceshipRepository) Create(ctx context.Context, s domain.Spaceship) (int64, error) {
	q := `INSERT INTO spaceships (name, class, crew, image, value, status)
	          VALUES (:name, :class, :crew, :image, :value, :status)`

	params := map[string]interface{}{
		"name":   s.Name,
		"class":  s.Class,
		"crew":   s.Crew,
		"image":  nullableString(s.Image),
		"value":  s.Value,
		"status": s.Status,
	}

	res, err := r.db.NamedExecContext(ctx, q, params)
	if err != nil {
		return 0, fmt.Errorf("insert spaceship: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get last insert id: %w", err)
	}
	return id, nil
}

func (r *SpaceshipRepository) Update(ctx context.Context, id int64, s domain.Spaceship) error {
	q := `Update spaceships 
	set name = :name, class = :class, crew = :crew, image = :image, value = :value, status = :status
	where id = :id`

	params := map[string]interface{}{
		"id":     id,
		"name":   s.Name,
		"class":  s.Class,
		"crew":   s.Crew,
		"image":  nullableString(s.Image),
		"value":  s.Value,
		"status": s.Status,
	}

	res, err := r.db.NamedExecContext(ctx, q, params)
	if err != nil {
		return fmt.Errorf("update spaceship: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SpaceshipRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM spaceships WHERE id = :id`

	res, err := r.db.NamedExecContext(ctx, query, map[string]interface{}{"id": id})
	if err != nil {
		return fmt.Errorf("delete spaceship: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func nullableString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func (r *SpaceshipRepository) countList(ctx context.Context, whereClause string, params map[string]interface{}) (int, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM spaceships %s", whereClause)

	boundQuery, args, err := bindNamed(r.db, query, params)
	if err != nil {
		return 0, err
	}

	var total int
	if err := r.db.GetContext(ctx, &total, boundQuery, args...); err != nil {
		return 0, fmt.Errorf("count spaceships: %w", err)
	}

	return total, nil
}

func bindNamed(db *sqlx.DB, query string, params map[string]interface{}) (string, []interface{}, error) {
	namedQuery, args, err := sqlx.Named(query, params)
	if err != nil {
		return "", nil, fmt.Errorf("bind named query: %w", err)
	}
	return db.Rebind(namedQuery), args, nil
}

func normalizePagination(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return page, perPage
}
