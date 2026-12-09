package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/Godwin-Coding/we-listen/backend/internal/db"
	"github.com/Godwin-Coding/we-listen/backend/internal/handlers"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("no .env file found, relying on system environment variables")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("failed to get database URL")
	}

	pool, err := db.Connect(context.Background(), dbURL) //connect returns a pool pointer and error (if any, else nil)
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}

	defer pool.Close()

	h := handlers.New(pool)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/api/health", h.Health)
	r.Get("/api/topics", h.ListTopics)

	log.Print("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
