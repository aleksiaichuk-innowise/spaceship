package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
	"github.com/aleksiaichuk-innowise/spaceship/internal/service"
	"github.com/aleksiaichuk-innowise/spaceship/internal/transport/http/dto"
	"github.com/aleksiaichuk-innowise/spaceship/pkg/httpresponse"
)

// SpaceshipHandler handles HTTP requests for spaceship endpoints.
type SpaceshipHandler struct {
	spaceshipService SpaceshipServicer
	validator        *validator.Validate
}

func NewSpaceshipHandler(spaceshipService SpaceshipServicer, v *validator.Validate) *SpaceshipHandler {
	return &SpaceshipHandler{
		spaceshipService: spaceshipService,
		validator:        v,
	}
}

// List godoc
// @Summary      List spaceships
// @Description  Returns a paginated list of spaceships with optional filtering
// @Tags         spaceships
// @Produce      json
// @Param        name     query     string  false  "Filter by name"
// @Param        class    query     string  false  "Filter by class"
// @Param        status   query     string  false  "Filter by status"
// @Param        page     query     int     false  "Page number"      default(1)
// @Param        per_page query     int     false  "Items per page"   default(20)
// @Success      200      {object}  dto.ListResponse
// @Failure      500      {object}  httpresponse.ErrorResponse
// @Router       /spaceships [get]
func (h *SpaceshipHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filter := domain.SpaceshipFilter{
		Name:    q.Get("name"),
		Class:   q.Get("class"),
		Status:  q.Get("status"),
		Page:    atoiDefault(q.Get("page"), 1),
		PerPage: atoiDefault(q.Get("per_page"), 20),
	}

	ships, total, err := h.spaceshipService.List(r.Context(), filter)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to list spaceships", "error", err)
		httpresponse.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to list spaceships", nil)
		return
	}

	items := make([]dto.SpaceshipListItem, 0, len(ships))
	for _, s := range ships {
		items = append(items, dto.NewSpaceshipListItem(s))
	}

	totalPages := (total + filter.PerPage - 1) / filter.PerPage
	if totalPages < 1 {
		totalPages = 1
	}

	httpresponse.WriteJSON(w, http.StatusOK, dto.ListResponse{
		Data: items,
		Meta: dto.PaginationMeta{
			Page:       filter.Page,
			PerPage:    filter.PerPage,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// Get godoc
// @Summary      Get a spaceship by ID
// @Description  Returns detailed information about a single spaceship along with its armaments
// @Tags         spaceships
// @Produce      json
// @Param        id   path      int  true  "Spaceship ID"
// @Success      200  {object}  dto.SpaceshipDetail
// @Failure      400  {object}  httpresponse.ErrorResponse
// @Failure      404  {object}  httpresponse.ErrorResponse
// @Router       /spaceships/{id} [get]
func (h *SpaceshipHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		httpresponse.WriteError(w, http.StatusBadRequest, "invalid_id", "id must be a positive integer", nil)
		return
	}

	ship, err := h.spaceshipService.Get(r.Context(), id)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpresponse.WriteJSON(w, http.StatusOK, dto.NewSpaceshipDetail(*ship))
}

// Create godoc
// @Summary      Create a new spaceship
// @Description  Creates a spaceship with its initial armaments
// @Tags         spaceships
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        input  body      dto.CreateSpaceshipRequest  true  "Spaceship creation payload"
// @Success      201    {object}  dto.SuccessResponse
// @Failure      400    {object}  httpresponse.ErrorResponse
// @Failure      401    {object}  httpresponse.ErrorResponse
// @Failure      422    {object}  httpresponse.ErrorResponse
// @Router       /spaceships [post]
func (h *SpaceshipHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateSpaceshipRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpresponse.WriteError(w, http.StatusBadRequest, "invalid_json", "request body is not valid JSON", nil)
		return
	}

	if err := h.validator.Struct(req); err != nil {
		httpresponse.WriteError(w, http.StatusUnprocessableEntity, "validation_failed", "request validation failed", validationDetails(err))
		return
	}

	if _, err := h.spaceshipService.Create(r.Context(), req.ToDomain()); err != nil {
		slog.ErrorContext(r.Context(), "failed to create spaceship", "error", err, "name", req.Name)
		httpresponse.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to create spaceship", nil)
		return
	}

	httpresponse.WriteJSON(w, http.StatusCreated, dto.SuccessResponse{Success: true})
}

// Update godoc
// @Summary      Update a spaceship
// @Description  Updates an existing spaceship and its armaments
// @Tags         spaceships
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id     path      int                         true  "Spaceship ID"
// @Param        input  body      dto.UpdateSpaceshipRequest  true  "Spaceship update payload"
// @Success      200    {object}  dto.SuccessResponse
// @Failure      400    {object}  httpresponse.ErrorResponse
// @Failure      401    {object}  httpresponse.ErrorResponse
// @Failure      404    {object}  httpresponse.ErrorResponse
// @Failure      422    {object}  httpresponse.ErrorResponse
// @Router       /spaceships/{id} [put]
func (h *SpaceshipHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		httpresponse.WriteError(w, http.StatusBadRequest, "invalid_id", "id must be a positive integer", nil)
		return
	}

	var req dto.UpdateSpaceshipRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpresponse.WriteError(w, http.StatusBadRequest, "invalid_json", "request body is not valid JSON", nil)
		return
	}

	if err := h.validator.Struct(req); err != nil {
		httpresponse.WriteError(w, http.StatusUnprocessableEntity, "validation_failed", "request validation failed", validationDetails(err))
		return
	}

	if err := h.spaceshipService.Update(r.Context(), id, req.ToDomain()); err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpresponse.WriteJSON(w, http.StatusOK, dto.SuccessResponse{Success: true})
}

// Delete godoc
// @Summary      Delete a spaceship
// @Description  Removes a spaceship by ID
// @Tags         spaceships
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Spaceship ID"
// @Success      200  {object}  dto.SuccessResponse
// @Failure      400  {object}  httpresponse.ErrorResponse
// @Failure      401  {object}  httpresponse.ErrorResponse
// @Failure      404  {object}  httpresponse.ErrorResponse
// @Router       /spaceships/{id} [delete]
func (h *SpaceshipHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		httpresponse.WriteError(w, http.StatusBadRequest, "invalid_id", "id must be a positive integer", nil)
		return
	}

	if err := h.spaceshipService.Delete(r.Context(), id); err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpresponse.WriteJSON(w, http.StatusOK, dto.SuccessResponse{Success: true})
}

func (h *SpaceshipHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, service.ErrSpaceshipNotFound) {
		httpresponse.WriteError(w, http.StatusNotFound, "not_found", "spaceship not found", nil)
		return
	}

	slog.ErrorContext(r.Context(), "unexpected service error", "error", err, "path", r.URL.Path)
	httpresponse.WriteError(w, http.StatusInternalServerError, "internal_error", "unexpected error", nil)
}

func parseIDParam(r *http.Request) (int64, error) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func atoiDefault(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return v
}
