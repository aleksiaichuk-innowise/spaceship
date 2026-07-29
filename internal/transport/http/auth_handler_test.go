package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aleksiaichuk-innowise/spaceship/internal/service"
	"github.com/aleksiaichuk-innowise/spaceship/internal/transport/http/dto"
)

func newTestAuthHandler() (*AuthHandler, *mockAuthService) {
	m := new(mockAuthService)
	h := NewAuthHandler(m, validator.New())
	return h, m
}

func TestAuthHandler_Login(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		setup          func(m *mockAuthService)
		wantStatusCode int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name: "returns 200 with access and refresh tokens on valid credentials",
			body: `{"username":"admin","password":"correct-password"}`,
			setup: func(m *mockAuthService) {
				m.On("Login", mock.Anything, "admin", "correct-password").
					Return("access.jwt.token", "refresh.jwt.token", nil).
					Once()
			},
			wantStatusCode: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var resp dto.LoginResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				assert.Equal(t, "access.jwt.token", resp.Token)
				assert.Equal(t, "refresh.jwt.token", resp.RefreshToken)
			},
		},
		{
			name: "returns 401 on invalid credentials",
			body: `{"username":"admin","password":"wrong-password"}`,
			setup: func(m *mockAuthService) {
				m.On("Login", mock.Anything, "admin", "wrong-password").
					Return("", "", service.ErrInvalidCredentials).
					Once()
			},
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:           "returns 422 when required fields are missing",
			body:           `{}`,
			setup:          func(m *mockAuthService) {},
			wantStatusCode: http.StatusUnprocessableEntity,
		},
		{
			name:           "returns 400 for malformed JSON",
			body:           `{"username":`,
			setup:          func(m *mockAuthService) {},
			wantStatusCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, m := newTestAuthHandler()
			if tt.setup != nil {
				tt.setup(m)
			}

			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			h.Login(rec, req)

			assert.Equal(t, tt.wantStatusCode, rec.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(t, rec.Body.Bytes())
			}
			m.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_Refresh(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		setup          func(m *mockAuthService)
		wantStatusCode int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name: "returns 200 with new token pair on valid refresh token",
			body: `{"refresh_token":"valid-refresh-token"}`,
			setup: func(m *mockAuthService) {
				m.On("Refresh", mock.Anything, "valid-refresh-token").
					Return("new.access.token", "new.refresh.token", nil).
					Once()
			},
			wantStatusCode: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var resp dto.LoginResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				assert.Equal(t, "new.access.token", resp.Token)
			},
		},
		{
			name: "returns 401 on invalid or expired refresh token",
			body: `{"refresh_token":"expired-token"}`,
			setup: func(m *mockAuthService) {
				m.On("Refresh", mock.Anything, "expired-token").
					Return("", "", service.ErrInvalidToken).
					Once()
			},
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:           "returns 422 when refresh_token is missing",
			body:           `{}`,
			setup:          func(m *mockAuthService) {},
			wantStatusCode: http.StatusUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, m := newTestAuthHandler()
			if tt.setup != nil {
				tt.setup(m)
			}

			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			h.Refresh(rec, req)

			assert.Equal(t, tt.wantStatusCode, rec.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(t, rec.Body.Bytes())
			}
			m.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_Logout(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		setup          func(m *mockAuthService)
		wantStatusCode int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name: "returns 200 on successful logout",
			body: `{"refresh_token":"some-refresh-token"}`,
			setup: func(m *mockAuthService) {
				m.On("Logout", mock.Anything, "some-refresh-token").Return(nil).Once()
			},
			wantStatusCode: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var resp dto.SuccessResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				assert.True(t, resp.Success)
			},
		},
		{
			name: "returns 500 when service fails",
			body: `{"refresh_token":"some-refresh-token"}`,
			setup: func(m *mockAuthService) {
				m.On("Logout", mock.Anything, "some-refresh-token").Return(assert.AnError).Once()
			},
			wantStatusCode: http.StatusInternalServerError,
		},
		{
			name:           "returns 422 when refresh_token is missing",
			body:           `{}`,
			setup:          func(m *mockAuthService) {},
			wantStatusCode: http.StatusUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, m := newTestAuthHandler()
			if tt.setup != nil {
				tt.setup(m)
			}

			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			h.Logout(rec, req)

			assert.Equal(t, tt.wantStatusCode, rec.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(t, rec.Body.Bytes())
			}
			m.AssertExpectations(t)
		})
	}
}
