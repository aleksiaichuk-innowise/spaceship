//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksiaichuk-innowise/spaceship/internal/transport/http/dto"
)

// setupTestServer инициализирует роутер с боевой сборкой мидлвар и хэндлеров.
// Если в проекте используется реальная тестовая БД (MySQL), здесь же
// передается тестовый *sqlx.DB и очищаются таблицы перед запуском.
func setupTestApp(t *testing.T) http.Handler {
	t.Helper()

	// TODO: Подставить здесь реальный конструктор роутера, например:
	// db := setupTestDB(t)
	// shipRepo := mysql.NewSpaceshipRepository(db)
	// armRepo := mysql.NewArmamentRepository(db)
	// shipSvc := service.NewSpaceshipService(shipRepo, armRepo)
	// handler := httphandler.NewSpaceshipHandler(shipSvc, validator.New())
	// return http.RegisterRoutes(handler, authMiddleware)

	return nil // заменяется на экземпляр chi.Router / http.Handler
}

func TestSpaceship_Integration_Lifecycle(t *testing.T) {
	app := setupTestApp(t)
	if app == nil {
		t.Skip("Пропуск интеграционного теста: setupTestApp не сконфигурирован с тестовым окружением/БД")
	}

	server := httptest.NewServer(app)
	defer server.Close()

	client := server.Client()

	var createdShipID int64

	t.Run("Create Spaceship", func(t *testing.T) {
		tests := []struct {
			name           string
			body           dto.CreateSpaceshipRequest
			wantStatusCode int
		}{
			{
				name: "success - create valid ship with armament",
				body: dto.CreateSpaceshipRequest{
					Name:   "Executor",
					Class:  "Super Star Destroyer",
					Crew:   280000,
					Value:  15000000.0,
					Status: "ACTIVE",
				},
				wantStatusCode: http.StatusCreated,
			},
			{
				name:           "failure - missing required fields",
				body:           dto.CreateSpaceshipRequest{},
				wantStatusCode: http.StatusUnprocessableEntity,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				payload, err := json.Marshal(tt.body)
				require.NoError(t, err)

				req, err := http.NewRequest(http.MethodPost, server.URL+"/api/v1/spaceships", bytes.NewReader(payload))
				require.NoError(t, err)
				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				require.NoError(t, err)
				defer resp.Body.Close()

				assert.Equal(t, tt.wantStatusCode, resp.StatusCode)

				if resp.StatusCode == http.StatusCreated {
					var res dto.SuccessResponse
					require.NoError(t, json.NewDecoder(resp.Body).Decode(&res))
					assert.True(t, res.Success)
				}
			})
		}
	})

	t.Run("Get & List Spaceships", func(t *testing.T) {
		tests := []struct {
			name           string
			path           string
			wantStatusCode int
		}{
			{
				name:           "success - list spaceships with default pagination",
				path:           "/api/v1/spaceships?page=1&per_page=10",
				wantStatusCode: http.StatusOK,
			},
			{
				name:           "failure - get non-existent ship",
				path:           "/api/v1/spaceships/999999",
				wantStatusCode: http.StatusNotFound,
			},
			{
				name:           "failure - invalid non-numeric ID",
				path:           "/api/v1/spaceships/invalid-id",
				wantStatusCode: http.StatusBadRequest,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				req, err := http.NewRequest(http.MethodGet, server.URL+tt.path, nil)
				require.NoError(t, err)

				resp, err := client.Do(req)
				require.NoError(t, err)
				defer resp.Body.Close()

				assert.Equal(t, tt.wantStatusCode, resp.StatusCode)
			})
		}
	})

	t.Run("Update Spaceship", func(t *testing.T) {
		tests := []struct {
			name           string
			shipID         string
			body           dto.UpdateSpaceshipRequest
			wantStatusCode int
		}{
			{
				name:   "failure - update non-existent ship",
				shipID: "999999",
				body: dto.UpdateSpaceshipRequest{
					Name:   "Unknown",
					Class:  "Frigate",
					Status: "IN_REPAIR",
				},
				wantStatusCode: http.StatusNotFound,
			},
			{
				name:           "failure - invalid update payload",
				shipID:         "1",
				body:           dto.UpdateSpaceshipRequest{},
				wantStatusCode: http.StatusUnprocessableEntity,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				payload, err := json.Marshal(tt.body)
				require.NoError(t, err)

				req, err := http.NewRequest(http.MethodPut, server.URL+"/api/v1/spaceships/"+tt.shipID, bytes.NewReader(payload))
				require.NoError(t, err)
				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				require.NoError(t, err)
				defer resp.Body.Close()

				assert.Equal(t, tt.wantStatusCode, resp.StatusCode)
			})
		}
	})

	t.Run("Delete Spaceship", func(t *testing.T) {
		_ = createdShipID // Используется, если в сценарии запоминался ID после POST

		tests := []struct {
			name           string
			shipID         string
			wantStatusCode int
		}{
			{
				name:           "failure - delete non-existent ship",
				shipID:         "999999",
				wantStatusCode: http.StatusNotFound,
			},
			{
				name:           "failure - invalid ID format",
				shipID:         "abc",
				wantStatusCode: http.StatusBadRequest,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				req, err := http.NewRequest(http.MethodDelete, server.URL+"/api/v1/spaceships/"+tt.shipID, nil)
				require.NoError(t, err)

				resp, err := client.Do(req)
				require.NoError(t, err)
				defer resp.Body.Close()

				assert.Equal(t, tt.wantStatusCode, resp.StatusCode)
			})
		}
	})
}
