package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/takiuddinahmed/goauthx/config"
)

// Database holds database connections
type Database struct {
	Postgres *sql.DB
	Redis    *redis.Client
}

// NewDatabase creates new database connections
func NewDatabase(cfg *config.Config) (*Database, error) {
	// Initialize PostgreSQL connection
	postgresDSN := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)

	db, err := sql.Open("postgres", postgresDSN)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	// Test PostgreSQL connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	// Initialize Redis connection
	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Test Redis connection
	if err := redisClient.Ping(redisClient.Context()).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return &Database{
		Postgres: db,
		Redis:    redisClient,
	}, nil
}

// Close closes all database connections
func (d *Database) Close() {
	if d.Postgres != nil {
		if err := d.Postgres.Close(); err != nil {
			log.Printf("Error closing postgres connection: %v", err)
		}
	}

	if d.Redis != nil {
		if err := d.Redis.Close(); err != nil {
			log.Printf("Error closing redis connection: %v", err)
		}
	}
}
