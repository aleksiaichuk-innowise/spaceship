package http

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/aleksiaichuk-innowise/spaceship/internal/service"
	"github.com/aleksiaichuk-innowise/spaceship/internal/transport/http/middleware"
)

func NewRouter(
	shipHandler *SpaceshipHandler,
	authHandler *AuthHandler,
	authService *service.AuthService,
) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.ClientIPFromRemoteAddr)
	r.Use(middleware.RequestLogger())
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)
			r.Post("/logout", authHandler.Logout)
		})

		r.Route("/spaceships", func(r chi.Router) {
			r.Get("/", shipHandler.List)
			r.Get("/{id}", shipHandler.Get)

			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAuth(authService))
				r.Post("/", shipHandler.Create)
				r.Put("/{id}", shipHandler.Update)
				r.Delete("/{id}", shipHandler.Delete)
			})
		})
	})

	return r
}
