package postgres

import (
	"context"
	"log"
	"time"

	"github.com/Pkra99/go_auth/internal/infrastructure/config"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func Connect(cfg *config.DatabaseConfig) (*pgxpool.Pool, error) {
	connectionString := cfg.ConnectionString()
	poolConfig, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, err
	}
	poolConfig.MaxConns = 10
	poolConfig.MinConns = 1
	poolConfig.MaxConnLifetime = 1 * time.Hour

	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	defer pool.Close()
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Error pinging the DB %v", err)
	}
	return pool, nil
}

// =============================================================================
// DATABASE CONNECTION
// =============================================================================

// STEP 1: Import required packages
// - context (for timeouts)
// - github.com/jackc/pgx/v5/pgxpool (connection pooling)
// - your config package

// STEP 2: Create Connect function
// - Accept config.DatabaseConfig as parameter
// - Return *pgxpool.Pool and error

// STEP 3: Build connection string
// - Use cfg.ConnectionString() method from config

// STEP 4: Parse pool config (optional but recommended)
// - pgxpool.ParseConfig(connectionString)
// - Set pool settings: MaxConns, MinConns, MaxConnLifetime

// STEP 5: Create connection pool
// - pgxpool.NewWithConfig(ctx, poolConfig)
// - Use context with timeout for initial connection

// STEP 6: Ping database to verify connection
// - pool.Ping(ctx)
// - Return error if ping fails

// STEP 7: Return pool
// - Return the pool for use in repositories

// STEP 8: Create Close function (optional helper)
// - pool.Close() for graceful shutdown
