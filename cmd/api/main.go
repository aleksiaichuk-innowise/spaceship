package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	db_conn "github.com/aleksiaichuk-innowise/spaceship/internal/repository/mysql/db"
	"github.com/aleksiaichuk-innowise/spaceship/pkg/logger"

	"github.com/go-playground/validator/v10"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"github.com/aleksiaichuk-innowise/spaceship/internal/config"
	mysqlrepo "github.com/aleksiaichuk-innowise/spaceship/internal/repository/mysql"
	"github.com/aleksiaichuk-innowise/spaceship/internal/service"
	transporthttp "github.com/aleksiaichuk-innowise/spaceship/internal/transport/http"

	_ "github.com/aleksiaichuk-innowise/spaceship/docs"
)

// @title           Imperial Fleet API
// @version         1.0
// @description     REST API for managing the Imperial Spacecraft inventory.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  ihar.aleksiaichuk@innowise.com

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer " followed by your JWT token.
func main() {
	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	logLevel := "info"
	if cfg.AppEnv == config.EnvLocal {
		logLevel = "debug"
	}

	_ = logger.Init(logger.Config{
		Level:     logLevel,
		AddSource: cfg.AppEnv == config.EnvLocal,
	})

	slog.Info("initializing application", "env", cfg.AppEnv)

	db, err := db_conn.NewMysql(cfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer func(db *sqlx.DB) {
		if err := db.Close(); err != nil {
			slog.Error("failed to close database connection", "error", err)
			os.Exit(1)
		}
	}(db)

	// Repositories
	spaceshipRepo := mysqlrepo.NewSpaceshipRepository(db)
	armamentRepo := mysqlrepo.NewArmamentRepository(db)
	userRepo := mysqlrepo.NewUserRepository(db)
	refreshTokenRepo := mysqlrepo.NewRefreshTokenRepository(db)

	// Services
	spaceshipService := service.NewSpaceshipService(spaceshipRepo, armamentRepo)
	authService := service.NewAuthService(userRepo, refreshTokenRepo, cfg.JWTSecret)

	// Validator
	v := validator.New()

	// Handlers
	spaceshipHandler := transporthttp.NewSpaceshipHandler(spaceshipService, v)
	authHandler := transporthttp.NewAuthHandler(authService, v)

	// HTTP layer
	router := transporthttp.NewRouter(spaceshipHandler, authHandler, authService)

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("Imperial Fleet API starting", "port", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// graceful shutdown section
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exiting")
}
