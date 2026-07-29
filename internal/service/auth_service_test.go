package service

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
)

const testJWTSecret = "test-secret-key-for-unit-tests-only"

func newTestAuthService() (*AuthService, *mockUserRepo, *mockRefreshTokenRepo) {
	userRepo := new(mockUserRepo)
	tokenRepo := new(mockRefreshTokenRepo)
	svc := NewAuthService(userRepo, tokenRepo, testJWTSecret)
	return svc, userRepo, tokenRepo
}

func hashPassword(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	return string(hash)
}

func TestAuthService_Login(t *testing.T) {
	hashedPassword := hashPassword(t, "correct-password")
	validUser := &domain.User{ID: 1, Username: "admin", PasswordHash: hashedPassword}

	tests := []struct {
		name     string
		username string
		password string
		setup    func(u *mockUserRepo, tr *mockRefreshTokenRepo)
		wantErr  bool
		errIs    error
		checkRes bool
	}{
		{
			name:     "returns access and refresh tokens on valid credentials",
			username: "admin",
			password: "correct-password",
			setup: func(u *mockUserRepo, tr *mockRefreshTokenRepo) {
				u.On("FindByUsername", mock.Anything, "admin").Return(validUser, nil).Once()
				tr.On("Create", mock.Anything, mock.AnythingOfType("*domain.RefreshToken")).Return(nil).Once()
			},
			wantErr:  false,
			checkRes: true,
		},
		{
			name:     "returns ErrInvalidCredentials when user does not exist",
			username: "ghost",
			password: "whatever",
			setup: func(u *mockUserRepo, tr *mockRefreshTokenRepo) {
				u.On("FindByUsername", mock.Anything, "ghost").Return((*domain.User)(nil), domain.ErrUserNotFound).Once()
			},
			wantErr: true,
			errIs:   ErrInvalidCredentials,
		},
		{
			name:     "returns ErrInvalidCredentials when password is wrong",
			username: "admin",
			password: "wrong-password",
			setup: func(u *mockUserRepo, tr *mockRefreshTokenRepo) {
				u.On("FindByUsername", mock.Anything, "admin").Return(validUser, nil).Once()
			},
			wantErr: true,
			errIs:   ErrInvalidCredentials,
		},
		{
			name:     "propagates unexpected user repository error",
			username: "admin",
			password: "whatever",
			setup: func(u *mockUserRepo, tr *mockRefreshTokenRepo) {
				u.On("FindByUsername", mock.Anything, "admin").Return((*domain.User)(nil), assert.AnError).Once()
			},
			wantErr: true,
		},
		{
			name:     "returns error when refresh token persistence fails",
			username: "admin",
			password: "correct-password",
			setup: func(u *mockUserRepo, tr *mockRefreshTokenRepo) {
				u.On("FindByUsername", mock.Anything, "admin").Return(validUser, nil).Once()
				tr.On("Create", mock.Anything, mock.Anything).Return(assert.AnError).Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, uRepo, tRepo := newTestAuthService()
			tt.setup(uRepo, tRepo)

			access, refresh, err := svc.Login(t.Context(), tt.username, tt.password)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errIs != nil {
					assert.ErrorIs(t, err, tt.errIs)
				}
			} else {
				require.NoError(t, err)
				if tt.checkRes {
					assert.NotEmpty(t, access)
					assert.NotEmpty(t, refresh)
				}
			}
			uRepo.AssertExpectations(t)
			tRepo.AssertExpectations(t)
		})
	}
}

func TestAuthService_Refresh(t *testing.T) {
	validToken := &domain.RefreshToken{
		UserID:    1,
		Token:     "valid-token",
		ExpiresAt: time.Now().Add(24 * time.Hour),
		Revoked:   false,
	}

	revokedToken := &domain.RefreshToken{
		UserID:    1,
		Token:     "reused-token",
		ExpiresAt: time.Now().Add(24 * time.Hour),
		Revoked:   true,
	}

	expiredToken := &domain.RefreshToken{
		UserID:    1,
		Token:     "expired-token",
		ExpiresAt: time.Now().Add(-1 * time.Hour),
		Revoked:   false,
	}

	tests := []struct {
		name         string
		refreshToken string
		setup        func(tr *mockRefreshTokenRepo)
		wantErr      bool
		errIs        error
	}{
		{
			name:         "rotates token and returns new pair on valid refresh token",
			refreshToken: "valid-token",
			setup: func(tr *mockRefreshTokenRepo) {
				tr.On("FindByToken", mock.Anything, "valid-token").Return(validToken, nil).Once()
				tr.On("Revoke", mock.Anything, "valid-token").Return(nil).Once()
				tr.On("Create", mock.Anything, mock.AnythingOfType("*domain.RefreshToken")).Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name:         "returns ErrInvalidToken when token does not exist",
			refreshToken: "unknown-token",
			setup: func(tr *mockRefreshTokenRepo) {
				tr.On("FindByToken", mock.Anything, "unknown-token").Return((*domain.RefreshToken)(nil), domain.ErrTokenNotFound).Once()
			},
			wantErr: true,
			errIs:   ErrInvalidToken,
		},
		{
			name:         "returns ErrInvalidToken and revokes all sessions on replay of a revoked token",
			refreshToken: "reused-token",
			setup: func(tr *mockRefreshTokenRepo) {
				tr.On("FindByToken", mock.Anything, "reused-token").Return(revokedToken, nil).Once()
				tr.On("RevokeAllForUser", mock.Anything, int64(1)).Return(nil).Once()
			},
			wantErr: true,
			errIs:   ErrInvalidToken,
		},
		{
			name:         "returns ErrInvalidToken when token is expired",
			refreshToken: "expired-token",
			setup: func(tr *mockRefreshTokenRepo) {
				tr.On("FindByToken", mock.Anything, "expired-token").Return(expiredToken, nil).Once()
			},
			wantErr: true,
			errIs:   ErrInvalidToken,
		},
		{
			name:         "returns error when rotation persistence fails",
			refreshToken: "valid-token",
			setup: func(tr *mockRefreshTokenRepo) {
				tr.On("FindByToken", mock.Anything, "valid-token").Return(validToken, nil).Once()
				tr.On("Revoke", mock.Anything, "valid-token").Return(nil).Once()
				tr.On("Create", mock.Anything, mock.Anything).Return(assert.AnError).Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _, tRepo := newTestAuthService()
			tt.setup(tRepo)

			access, refresh, err := svc.Refresh(t.Context(), tt.refreshToken)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errIs != nil {
					assert.ErrorIs(t, err, tt.errIs)
				}
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, access)
				assert.NotEmpty(t, refresh)
				assert.NotEqual(t, tt.refreshToken, refresh)
			}
			tRepo.AssertExpectations(t)
		})
	}
}

func TestAuthService_Logout(t *testing.T) {
	tests := []struct {
		name         string
		refreshToken string
		setup        func(tr *mockRefreshTokenRepo)
		wantErr      bool
	}{
		{
			name:         "revokes the refresh token",
			refreshToken: "some-token",
			setup: func(tr *mockRefreshTokenRepo) {
				tr.On("Revoke", mock.Anything, "some-token").Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name:         "treats already-missing token as a successful logout",
			refreshToken: "already-gone",
			setup: func(tr *mockRefreshTokenRepo) {
				tr.On("Revoke", mock.Anything, "already-gone").Return(domain.ErrTokenNotFound).Once()
			},
			wantErr: false,
		},
		{
			name:         "propagates unexpected repository error",
			refreshToken: "some-token",
			setup: func(tr *mockRefreshTokenRepo) {
				tr.On("Revoke", mock.Anything, "some-token").Return(assert.AnError).Once()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _, tRepo := newTestAuthService()
			tt.setup(tRepo)

			err := svc.Logout(t.Context(), tt.refreshToken)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			tRepo.AssertExpectations(t)
		})
	}
}

func TestAuthService_ValidateToken(t *testing.T) {
	svc, _, _ := newTestAuthService()

	validToken, err := svc.generateAccessToken(42)
	require.NoError(t, err)

	otherSvc := &AuthService{jwtSecret: []byte("a-completely-different-secret")}
	wrongSecretToken, err := otherSvc.generateAccessToken(1)
	require.NoError(t, err)

	expiredClaims := Claims{
		UserID: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}
	expiredTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims)
	expiredToken, err := expiredTokenObj.SignedString([]byte(testJWTSecret))
	require.NoError(t, err)

	tests := []struct {
		name       string
		tokenStr   string
		wantUserID int64
		wantErr    bool
		errIs      error
	}{
		{
			name:       "returns user ID for a valid token",
			tokenStr:   validToken,
			wantUserID: 42,
			wantErr:    false,
		},
		{
			name:     "returns ErrInvalidToken for a malformed token",
			tokenStr: "not-a-jwt",
			wantErr:  true,
			errIs:    ErrInvalidToken,
		},
		{
			name:     "returns ErrInvalidToken for a token signed with a different secret",
			tokenStr: wrongSecretToken,
			wantErr:  true,
			errIs:    ErrInvalidToken,
		},
		{
			name:     "returns ErrInvalidToken for an expired token",
			tokenStr: expiredToken,
			wantErr:  true,
			errIs:    ErrInvalidToken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID, err := svc.ValidateToken(tt.tokenStr)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errIs != nil {
					assert.ErrorIs(t, err, tt.errIs)
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantUserID, userID)
			}
		})
	}
}
