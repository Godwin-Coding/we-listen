package db

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect creates a connection pool and checks the database is reachable
// ctx uses whatever context is passed into it in main.go, like context.Background() or context.WithTimeout(context.Background(), ...)
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close() // close first before returning the Ping error or else connections will leak
		return nil, err
	}

	return pool, nil
}
