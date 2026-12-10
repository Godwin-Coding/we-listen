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

	jwtSecret := []byte(os.Getenv("JWT_SECRET")) // convert jwt from string to bytes
	if len(jwtSecret) == 0 {
		log.Fatal("failed to retrieve jwt")
	}
	h := handlers.New(pool, jwtSecret)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	
	//public routes
	r.Get("/api/health", h.HealthHandler)
	r.Get("/api/topics", h.ListTopicsHandler)

	r.Post("/api/auth/register", h.RegisterHandler)
	r.Post("/api/auth/login", h.LoginHandler)


	//routes requiring authentication
	r.Group(func(r chi.Router) {
		r.Use(h.RequireAuth) // wrap all handers below in RequireAuth
		
		r.Get("/api/auth/me", h.MeHandler)
	})

	log.Print("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
