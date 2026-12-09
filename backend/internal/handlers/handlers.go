package handlers

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

// Handler struct holds what every handler needs, which is the pool of connections
type Handler struct {
	DB *pgxpool.Pool // holds the address of the pool of connections
	JWTSecret []byte
}

// New takes in the address of a pool and returns the address of a Handler, with the Handler having a certain connection pool
func New(db *pgxpool.Pool, jwt []byte) *Handler { // *Handler => the return type is an address to a Handler object with fields set
	return &Handler{ // Handler{} builds the Handler with the pool set, then '&' returns its address
		DB: db,
		JWTSecret: jwt,
	}
}
