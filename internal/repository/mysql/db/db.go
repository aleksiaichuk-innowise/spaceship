package db

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/aleksiaichuk-innowise/spaceship/internal/config"
	"github.com/jmoiron/sqlx"
)

// Database pool and retry constants.
const (
	maxOpenConns    = 25
	maxIdleConns    = 25
	connMaxLifetime = 5 * time.Minute

	maxConnectRetries = 10
	retryDelay        = 2 * time.Second
)

// NewMysql creates a new database connection with retry logic and connection pooling.
func NewMysql(cfg *config.Config) (*sqlx.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	var db *sql.DB
	var err error

	for i := 1; i <= maxConnectRetries; i++ {
		db, err = sql.Open("mysql", dsn)
		if err == nil {
			if pingErr := db.Ping(); pingErr == nil {
				break
			}
		}
		log.Printf("waiting for database connection... (%d/%d)", i, maxConnectRetries)
		time.Sleep(retryDelay)
	}

	if err != nil {
		return nil, fmt.Errorf("could not connect to database: %w", err)
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(connMaxLifetime)

	return sqlx.NewDb(db, "mysql"), nil
}
