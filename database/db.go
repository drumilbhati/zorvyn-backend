package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getDBConfig() (host, port, user, password, dbName, sslMode string) {
	host = envOrDefault("DB_HOST", "localhost")
	port = envOrDefault("DB_PORT", "5432")
	sslMode = envOrDefault("DB_SSLMODE", "disable")

	user = os.Getenv("DB_USER")
	if user == "" {
		user = envOrDefault("POSTGRES_USER", "postgres")
	}

	password = os.Getenv("DB_PASSWORD")
	if password == "" {
		password = envOrDefault("POSTGRES_PASSWORD", "postgres")
	}

	dbName = os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = envOrDefault("POSTGRES_DB", "postgres")
	}

	return host, port, user, password, dbName, sslMode
}

func NewPostgresDB() (*sql.DB, error) {
	host, port, user, password, dbName, sslMode := getDBConfig()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host,
		port,
		user,
		password,
		dbName,
		sslMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}
