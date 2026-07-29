package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
	"github.com/jmoiron/sqlx"
)

type refreshTokenRow struct {
	ID        int64     `db:"id"`
	UserID    int64     `db:"user_id"`
	Token     string    `db:"token"`
	ExpiresAt time.Time `db:"expires_at"`
	CreatedAt time.Time `db:"created_at"`
	Revoked   bool      `db:"revoked"`
}

func (r refreshTokenRow) toDomain() domain.RefreshToken {
	return domain.RefreshToken{
		ID:        r.ID,
		UserID:    r.UserID,
		Token:     r.Token,
		ExpiresAt: r.ExpiresAt,
		CreatedAt: r.CreatedAt,
		Revoked:   r.Revoked,
	}
}

// RefreshTokenRepository provides MySQL persistence for refresh tokens.
type RefreshTokenRepository struct {
	db *sqlx.DB
}

func NewRefreshTokenRepository(db *sqlx.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, t *domain.RefreshToken) error {
	q := `INSERT INTO refresh_tokens (user_id, token, expires_at)
	      VALUES (:user_id, :token, :expires_at)`

	params := map[string]interface{}{
		"user_id":    t.UserID,
		"token":      t.Token,
		"expires_at": t.ExpiresAt,
	}

	_, err := r.db.NamedExecContext(ctx, q, params)
	if err != nil {
		return fmt.Errorf("create refresh token: %w", err)
	}
	return nil
}

func (r *RefreshTokenRepository) FindByToken(ctx context.Context, token string) (*domain.RefreshToken, error) {
	q := `SELECT id, user_id, token, expires_at, created_at, revoked
	      FROM refresh_tokens WHERE token = ?`

	var row refreshTokenRow
	err := r.db.GetContext(ctx, &row, q, token)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTokenNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find refresh token: %w", err)
	}

	t := row.toDomain()
	return &t, nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, token string) error {
	q := `UPDATE refresh_tokens SET revoked = TRUE WHERE token = ?`
	res, err := r.db.ExecContext(ctx, q, token)
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if affected == 0 {
		return domain.ErrTokenNotFound
	}
	return nil
}

func (r *RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID int64) error {
	q := `UPDATE refresh_tokens SET revoked = TRUE WHERE user_id = ?`
	_, err := r.db.ExecContext(ctx, q, userID)
	if err != nil {
		return fmt.Errorf("revoke all refresh tokens for user: %w", err)
	}
	return nil
}
