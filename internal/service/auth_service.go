package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"time"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	// ErrInvalidCredentials is returned when login credentials are incorrect.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidToken is returned when a token is missing, malformed, expired, or revoked.
	ErrInvalidToken = errors.New("invalid or expired token")
)

// Claims represents the custom JWT claims used for access tokens.
type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

// AuthService implements authentication and token management logic.
type AuthService struct {
	userRepo  domain.UserRepository
	tokenRepo domain.RefreshTokenRepository
	jwtSecret []byte
}

func NewAuthService(userRepo domain.UserRepository, tokenRepo domain.RefreshTokenRepository, jwtSecret string) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (string, string, error) {
	user, err := s.userRepo.FindByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return "", "", ErrInvalidCredentials
		}
		return "", "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", "", ErrInvalidCredentials
	}

	accessToken, err := s.generateAccessToken(user.ID)
	if err != nil {
		return "", "", err
	}

	refreshTokenStr, err := generateRandomToken()
	if err != nil {
		return "", "", err
	}

	refreshTokenModel := &domain.RefreshToken{
		UserID:    user.ID,
		Token:     refreshTokenStr,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	err = s.tokenRepo.Create(ctx, refreshTokenModel)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshTokenStr, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshTokenStr string) (string, string, error) {
	tokenModel, err := s.tokenRepo.FindByToken(ctx, refreshTokenStr)
	if err != nil {
		if errors.Is(err, domain.ErrTokenNotFound) {
			return "", "", ErrInvalidToken
		}
		return "", "", err
	}

	if tokenModel.Revoked {

		slog.WarnContext(ctx, "security alert: refresh token replay attack detected",
			"user_id", tokenModel.UserID,
		)

		_ = s.tokenRepo.RevokeAllForUser(ctx, tokenModel.UserID)
		return "", "", ErrInvalidToken
	}

	if time.Now().After(tokenModel.ExpiresAt) {
		return "", "", ErrInvalidToken
	}

	// Rotate token: revoke current one
	err = s.tokenRepo.Revoke(ctx, refreshTokenStr)
	if err != nil {
		return "", "", err
	}

	// Generate new access token (valid for 15m)
	accessToken, err := s.generateAccessToken(tokenModel.UserID)
	if err != nil {
		return "", "", err
	}

	// Generate new refresh token (valid for 7d)
	newRefreshTokenStr, err := generateRandomToken()
	if err != nil {
		return "", "", err
	}

	newRefreshTokenModel := &domain.RefreshToken{
		UserID:    tokenModel.UserID,
		Token:     newRefreshTokenStr,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	err = s.tokenRepo.Create(ctx, newRefreshTokenModel)
	if err != nil {
		return "", "", err
	}

	return accessToken, newRefreshTokenStr, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshTokenStr string) error {
	err := s.tokenRepo.Revoke(ctx, refreshTokenStr)
	if err != nil && !errors.Is(err, domain.ErrTokenNotFound) {
		return err
	}
	return nil
}

func (s *AuthService) ValidateToken(tokenStr string) (int64, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return s.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return 0, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return 0, ErrInvalidToken
	}

	return claims.UserID, nil
}

func (s *AuthService) generateAccessToken(userID int64) (string, error) {
	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func generateRandomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
