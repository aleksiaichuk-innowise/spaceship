package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
	"github.com/aleksiaichuk-innowise/spaceship/internal/service"
	"github.com/aleksiaichuk-innowise/spaceship/internal/transport/http/dto"
)

func newTestSpaceshipHandler() (*SpaceshipHandler, *mockSpaceshipService) {
	m := new(mockSpaceshipService)
	h := NewSpaceshipHandler(m, validator.New())
	return h, m
}

// withChiURLParam injects a chi URL param into the request context,
// mimicking what chi's router does when matching e.g. "/{id}".
func withChiURLParam(r *http.Request, key, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, value)
	ctx := context.WithValue(r.Context(), chi.RouteCtxKey, rctx)
	return r.WithContext(ctx)
}

func TestSpaceshipHandler_List(t *testing.T) {
	ships := []domain.Spaceship{
		{ID: 1, Name: "Devastator", Status: domain.StatusOperational},
		{ID: 2, Name: "Red Five", Status: domain.StatusDamaged},
	}

	tests := []struct {
		name           string
		url            string
		setup          func(m *mockSpaceshipService)
		wantStatusCode int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name: "returns 200 with mapped items and pagination meta",
			url:  "/api/v1/spaceships?status=operational",
			setup: func(m *mockSpaceshipService) {
				m.On("List", mock.Anything, mock.AnythingOfType("domain.SpaceshipFilter")).
					Return(ships, 2, nil).
					Once()
			},
			wantStatusCode: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var resp dto.ListResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				assert.Len(t, resp.Data, 2)
				assert.Equal(t, "Devastator", resp.Data[0].Name)
				assert.Equal(t, 2, resp.Meta.Total)
			},
		},
		{
			name: "applies default pagination when page/per_page are absent",
			url:  "/api/v1/spaceships",
			setup: func(m *mockSpaceshipService) {
				m.On("List", mock.Anything, mock.MatchedBy(func(f domain.SpaceshipFilter) bool {
					return f.Page == 1 && f.PerPage == 20
				})).Return([]domain.Spaceship{}, 0, nil).Once()
			},
			wantStatusCode: http.StatusOK,
		},
		{
			name: "returns 500 when service fails",
			url:  "/api/v1/spaceships",
			setup: func(m *mockSpaceshipService) {
				m.On("List", mock.Anything, mock.Anything).
					Return([]domain.Spaceship(nil), 0, assert.AnError).
					Once()
			},
			wantStatusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, m := newTestSpaceshipHandler()
			if tt.setup != nil {
				tt.setup(m)
			}

			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			rec := httptest.NewRecorder()

			h.List(rec, req)

			assert.Equal(t, tt.wantStatusCode, rec.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(t, rec.Body.Bytes())
			}
			m.AssertExpectations(t)
		})
	}
}

func TestSpaceshipHandler_Get(t *testing.T) {
	testShip := &domain.Spaceship{
		ID:     1,
		Name:   "Devastator",
		Class:  "Star Destroyer",
		Crew:   35000,
		Value:  1999.99,
		Status: domain.StatusOperational,
		Armament: []domain.Armament{
			{Title: "Turbo Laser", Qty: 60},
		},
	}

	tests := []struct {
		name           string
		idParam        string
		setup          func(m *mockSpaceshipService)
		wantStatusCode int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name:    "returns 200 with full detail including armament",
			idParam: "1",
			setup: func(m *mockSpaceshipService) {
				m.On("Get", mock.Anything, int64(1)).Return(testShip, nil).Once()
			},
			wantStatusCode: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var resp dto.SpaceshipDetail
				require.NoError(t, json.Unmarshal(body, &resp))
				assert.Equal(t, "Devastator", resp.Name)
				require.Len(t, resp.Armament, 1)
				assert.Equal(t, "Turbo Laser", resp.Armament[0].Title)
			},
		},
		{
			name:    "returns 404 when spaceship not found",
			idParam: "999",
			setup: func(m *mockSpaceshipService) {
				m.On("Get", mock.Anything, int64(999)).
					Return((*domain.Spaceship)(nil), service.ErrSpaceshipNotFound).
					Once()
			},
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "returns 400 for non-numeric id",
			idParam:        "abc",
			setup:          func(m *mockSpaceshipService) {},
			wantStatusCode: http.StatusBadRequest,
		},
		{
			name:           "returns 400 for zero or negative id",
			idParam:        "0",
			setup:          func(m *mockSpaceshipService) {},
			wantStatusCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, m := newTestSpaceshipHandler()
			if tt.setup != nil {
				tt.setup(m)
			}

			req := httptest.NewRequest(http.MethodGet, "/api/v1/spaceships/"+tt.idParam, nil)
			req = withChiURLParam(req, "id", tt.idParam)
			rec := httptest.NewRecorder()

			h.Get(rec, req)

			assert.Equal(t, tt.wantStatusCode, rec.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(t, rec.Body.Bytes())
			}
			m.AssertExpectations(t)
		})
	}
}

func TestSpaceshipHandler_Create(t *testing.T) {
	validBody := dto.CreateSpaceshipRequest{
		Name:   "Devastator",
		Class:  "Star Destroyer",
		Crew:   35000,
		Value:  1999.99,
		Status: "operational",
	}

	tests := []struct {
		name           string
		body           interface{}
		rawBody        []byte
		setup          func(m *mockSpaceshipService)
		wantStatusCode int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name: "returns 201 on valid payload",
			body: validBody,
			setup: func(m *mockSpaceshipService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*domain.Spaceship")).
					Return(int64(1), nil).
					Once()
			},
			wantStatusCode: http.StatusCreated,
			checkResponse: func(t *testing.T, body []byte) {
				var resp dto.SuccessResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				assert.True(t, resp.Success)
			},
		},
		{
			name:           "returns 422 when required fields are missing",
			body:           dto.CreateSpaceshipRequest{},
			setup:          func(m *mockSpaceshipService) {},
			wantStatusCode: http.StatusUnprocessableEntity,
		},
		{
			name: "returns 422 for invalid status enum value",
			body: dto.CreateSpaceshipRequest{
				Name:   "Devastator",
				Class:  "Star Destroyer",
				Status: "on_fire",
			},
			setup:          func(m *mockSpaceshipService) {},
			wantStatusCode: http.StatusUnprocessableEntity,
		},
		{
			name:           "returns 400 for malformed JSON",
			rawBody:        []byte(`{"name":`),
			setup:          func(m *mockSpaceshipService) {},
			wantStatusCode: http.StatusBadRequest,
		},
		{
			name: "returns 500 when service fails",
			body: dto.CreateSpaceshipRequest{
				Name: "Devastator", Class: "Star Destroyer", Status: "operational",
			},
			setup: func(m *mockSpaceshipService) {
				m.On("Create", mock.Anything, mock.Anything).
					Return(int64(0), assert.AnError).
					Once()
			},
			wantStatusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, m := newTestSpaceshipHandler()
			if tt.setup != nil {
				tt.setup(m)
			}

			var bodyReader io.Reader
			if tt.rawBody != nil {
				bodyReader = bytes.NewReader(tt.rawBody)
			} else {
				buf, _ := json.Marshal(tt.body)
				bodyReader = bytes.NewReader(buf)
			}

			req := httptest.NewRequest(http.MethodPost, "/api/v1/spaceships", bodyReader)
			rec := httptest.NewRecorder()

			h.Create(rec, req)

			assert.Equal(t, tt.wantStatusCode, rec.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(t, rec.Body.Bytes())
			}
			m.AssertExpectations(t)
		})
	}
}

func TestSpaceshipHandler_Update(t *testing.T) {
	validBody := dto.UpdateSpaceshipRequest{
		Name: "Devastator", Class: "Star Destroyer", Status: "damaged",
	}

	tests := []struct {
		name           string
		idParam        string
		body           dto.UpdateSpaceshipRequest
		setup          func(m *mockSpaceshipService)
		wantStatusCode int
	}{
		{
			name:    "returns 200 on valid update",
			idParam: "1",
			body:    validBody,
			setup: func(m *mockSpaceshipService) {
				m.On("Update", mock.Anything, int64(1), mock.AnythingOfType("*domain.Spaceship")).
					Return(nil).
					Once()
			},
			wantStatusCode: http.StatusOK,
		},
		{
			name:    "returns 404 when spaceship does not exist",
			idParam: "999",
			body:    dto.UpdateSpaceshipRequest{Name: "X", Class: "Y", Status: "operational"},
			setup: func(m *mockSpaceshipService) {
				m.On("Update", mock.Anything, int64(999), mock.Anything).
					Return(service.ErrSpaceshipNotFound).
					Once()
			},
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "returns 422 on invalid payload",
			idParam:        "1",
			body:           dto.UpdateSpaceshipRequest{},
			setup:          func(m *mockSpaceshipService) {},
			wantStatusCode: http.StatusUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, m := newTestSpaceshipHandler()
			if tt.setup != nil {
				tt.setup(m)
			}

			buf, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPut, "/api/v1/spaceships/"+tt.idParam, bytes.NewReader(buf))
			req = withChiURLParam(req, "id", tt.idParam)
			rec := httptest.NewRecorder()

			h.Update(rec, req)

			assert.Equal(t, tt.wantStatusCode, rec.Code)
			m.AssertExpectations(t)
		})
	}
}

func TestSpaceshipHandler_Delete(t *testing.T) {
	tests := []struct {
		name           string
		idParam        string
		setup          func(m *mockSpaceshipService)
		wantStatusCode int
	}{
		{
			name:    "returns 200 on successful delete",
			idParam: "1",
			setup: func(m *mockSpaceshipService) {
				m.On("Delete", mock.Anything, int64(1)).Return(nil).Once()
			},
			wantStatusCode: http.StatusOK,
		},
		{
			name:    "returns 404 when spaceship does not exist",
			idParam: "999",
			setup: func(m *mockSpaceshipService) {
				m.On("Delete", mock.Anything, int64(999)).
					Return(service.ErrSpaceshipNotFound).
					Once()
			},
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "returns 400 for invalid id",
			idParam:        "abc",
			setup:          func(m *mockSpaceshipService) {},
			wantStatusCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, m := newTestSpaceshipHandler()
			if tt.setup != nil {
				tt.setup(m)
			}

			req := httptest.NewRequest(http.MethodDelete, "/api/v1/spaceships/"+tt.idParam, nil)
			req = withChiURLParam(req, "id", tt.idParam)
			rec := httptest.NewRecorder()

			h.Delete(rec, req)

			assert.Equal(t, tt.wantStatusCode, rec.Code)
			m.AssertExpectations(t)
		})
	}
}
