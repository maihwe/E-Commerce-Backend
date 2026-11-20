package database

import (
	"context"
	"e-commerce-backend/utils"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect opens a connection pool to our PostgreSQL database.
//
// The connection string is read from the DATABASE_URL
// environment variable so that credentials never live
// inside the source code.
func Connect() (*pgxpool.Pool, error) {

	// Read the database connection string
	// from the DATABASE_URL environment variable.
	databaseURL := os.Getenv("DATABASE_URL")

	// Make sure the connection string exists.
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}
	if utils.HostedMode() {
		parsed, err := url.Parse(databaseURL)
		if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
			return nil, fmt.Errorf("hosted DATABASE_URL must be a PostgreSQL URL")
		}
		query := parsed.Query()
		if mode := query.Get("sslmode"); mode != "" && mode != "require" && mode != "verify-ca" && mode != "verify-full" {
			return nil, fmt.Errorf("hosted database connections require TLS")
		}
		if query.Get("sslmode") == "" {
			query.Set("sslmode", "require")
		}
		parsed.RawQuery = query.Encode()
		databaseURL = parsed.String()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Create a connection pool.
	//
	// A pool keeps a small number of connections open
	// and reuses them, which is much faster than
	// connecting again for every request.
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	if utils.HostedMode() {
		config.MaxConns = 10
		config.ConnConfig.RuntimeParams["statement_timeout"] = "30000"
	}
	if value := os.Getenv("DB_MAX_CONNS"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 100 {
			return nil, fmt.Errorf("DB_MAX_CONNS must be between 1 and 100")
		}
		config.MaxConns = int32(limit)
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)

	// Return the error if the pool could not be created.
	if err != nil {
		return nil, err
	}

	// Test that the database is actually reachable.
	//
	// Creating a pool does not connect immediately,
	// so we ping to be sure the credentials and
	// network are working before the server starts.
	err = pool.Ping(ctx)

	if err != nil {

		// Close the pool we just created so we do
		// not leak connections when the ping fails.
		pool.Close()

		return nil, err
	}

	// Return the working connection pool.
	return pool, nil
}
