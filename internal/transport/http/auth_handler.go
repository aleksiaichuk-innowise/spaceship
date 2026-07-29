package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"

	"github.com/aleksiaichuk-innowise/spaceship/internal/service"
	"github.com/aleksiaichuk-innowise/spaceship/internal/transport/http/dto"
	"github.com/aleksiaichuk-innowise/spaceship/pkg/httpresponse"
)

// AuthHandler handles HTTP requests for authentication endpoints.
type AuthHandler struct {
	authService AuthServicer
	validator   *validator.Validate
}

func NewAuthHandler(authService AuthServicer, v *validator.Validate) *AuthHandler {
	return &AuthHandler{authService: authService, validator: v}
}

// Login godoc
// @Summary      Authenticate a user
// @Description  Exchanges username and password for access and refresh tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input  body      dto.LoginRequest  true  "Login credentials"
// @Success      200    {object}  dto.LoginResponse
// @Failure      400    {object}  httpresponse.ErrorResponse
// @Failure      401    {object}  httpresponse.ErrorResponse
// @Failure      422    {object}  httpresponse.ErrorResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpresponse.WriteError(w, http.StatusBadRequest, "invalid_json", "request body is not valid JSON", nil)
		return
	}

	if err := h.validator.Struct(req); err != nil {
		httpresponse.WriteError(w, http.StatusUnprocessableEntity, "validation_failed", "request validation failed", validationDetails(err))
		return
	}

	accessToken, refreshToken, err := h.authService.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			httpresponse.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "username or password is incorrect", nil)
			return
		}
		slog.ErrorContext(r.Context(), "login failed with internal error",
			"error", err,
			"username", req.Username,
		)

		httpresponse.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to log in", nil)
		return
	}

	httpresponse.WriteJSON(w, http.StatusOK, dto.LoginResponse{
		Token:        accessToken,
		RefreshToken: refreshToken,
	})
}

// Refresh godoc
// @Summary      Refresh access token
// @Description  Issues a new access token using a valid refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input  body      dto.RefreshRequest  true  "Refresh token payload"
// @Success      200    {object}  dto.LoginResponse
// @Failure      400    {object}  httpresponse.ErrorResponse
// @Failure      401    {object}  httpresponse.ErrorResponse
// @Failure      422    {object}  httpresponse.ErrorResponse
// @Router       /auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req dto.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpresponse.WriteError(w, http.StatusBadRequest, "invalid_json", "request body is not valid JSON", nil)
		return
	}

	if err := h.validator.Struct(req); err != nil {
		httpresponse.WriteError(w, http.StatusUnprocessableEntity, "validation_failed", "request validation failed", validationDetails(err))
		return
	}

	accessToken, refreshToken, err := h.authService.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, service.ErrInvalidToken) {
			httpresponse.WriteError(w, http.StatusUnauthorized, "invalid_token", "invalid or expired refresh token", nil)
			return
		}
		slog.ErrorContext(r.Context(), "failed to refresh token", "error", err)
		httpresponse.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to refresh token", nil)
		return
	}

	httpresponse.WriteJSON(w, http.StatusOK, dto.LoginResponse{
		Token:        accessToken,
		RefreshToken: refreshToken,
	})
}

// Logout godoc
// @Summary      Revoke refresh token
// @Description  Invalidates the provided refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input  body      dto.LogoutRequest  true  "Logout payload"
// @Success      200    {object}  dto.SuccessResponse
// @Failure      400    {object}  httpresponse.ErrorResponse
// @Failure      422    {object}  httpresponse.ErrorResponse
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req dto.LogoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpresponse.WriteError(w, http.StatusBadRequest, "invalid_json", "request body is not valid JSON", nil)
		return
	}

	if err := h.validator.Struct(req); err != nil {
		httpresponse.WriteError(w, http.StatusUnprocessableEntity, "validation_failed", "request validation failed", validationDetails(err))
		return
	}

	if err := h.authService.Logout(r.Context(), req.RefreshToken); err != nil {
		slog.ErrorContext(r.Context(), "failed to logout user", "error", err)
		httpresponse.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to log out", nil)
		return
	}

	httpresponse.WriteJSON(w, http.StatusOK, dto.SuccessResponse{Success: true})
}
