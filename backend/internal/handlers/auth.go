package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Godwin-Coding/we-listen/backend/internal/auth"
	"github.com/Godwin-Coding/we-listen/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// POST /api/auth/register
func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var c credentials
	// checking the req is a valid json and saving the credentials into c
	err := json.NewDecoder(r.Body).Decode(&c)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	// checking for spaces in username
	b4 := c.Username
	c.Username = strings.TrimSpace(c.Username)
	if c.Username != b4 || strings.Contains(c.Username, " ") {
		writeError(w, http.StatusBadRequest, "invalid username - no spaces allowed")
		return
	}

	// checking for caps in username
	b4 = c.Username
	c.Username = strings.ToLower(c.Username)
	if c.Username != b4 {
		writeError(w, http.StatusBadRequest, "invalid username - no capitalised letters allowed")
		return
	}

	// checking for valid username length
	if utf8.RuneCountInString(c.Username) < 3 || utf8.RuneCountInString(c.Username) > 30 {
		writeError(w, http.StatusBadRequest, "invalid username - username must be 3 to 30 characters long")
		return
	}

	// checking for valid password byte length (bcrypt max length is 72 bytes)
	if len(c.Password) < 8 || len(c.Password) > 72 {
		writeError(w, http.StatusBadRequest, "invalid password - password must be 8 to 72 bytes long")
		return
	}

	// hash the client's password that they input
	hash, err := auth.HashPassword(c.Password)
	if err != nil {
		log.Println("failed to hash password", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return 
	}

	// try inserting the new user entry into the db
	// error if there's already a user with the specified username, else save the user's details into 'user' for us to return
	var user models.User
	err = h.DB.QueryRow(r.Context(),
		`INSERT INTO users (username, password_hash) VALUES ($1, $2) 
		RETURNING id, username, is_admin, created_at`,
		c.Username, hash,
	).Scan(&user.ID, &user.Username, &user.IsAdmin, &user.CreatedAt)
	
	

	// HANDLING SPECIAL POSTGRES ERROR
	// *pgconn.PgError is a struct pointer representing the error returned directly by the PostgreSQL server
	var postgresErr *pgconn.PgError
	// errors.As --> is arg1 an arg2 error? if so, save it into arg2
	if errors.As(err, &postgresErr) && postgresErr.Code == "23505" {
		writeError(w, http.StatusConflict, "username is already taken, please try another one")
		return
	}

	// handling other errors that are not from Postgres
	if err != nil {
		log.Println("error @ RegisterHandler: insert user: ", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

// POST /api/auth/login
func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	// checking the req is a valid json and saving the credentials into c
	var c credentials
	err := json.NewDecoder(r.Body).Decode(&c)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	// finding the user by their username
	// save their id, username, created_at and is_admin entries into models.user
	// 'user' is eventually returned to the client, so we don't want to show them the hash for our password we generate
	var userPasswordHash string
	var user models.User
	err = h.DB.QueryRow(r.Context(), 
		`SELECT id, username, created_at, is_admin, password_hash
		FROM users WHERE username = $1`,
	strings.ToLower(c.Username), 
	).Scan(&user.ID, &user.Username, &user.CreatedAt, &user.IsAdmin, &userPasswordHash)

	// for invalid username - same error msg as invalid pw to prevent user enumeration attacks
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	} 

	// other errors from db
	if err != nil {
		log.Println("error @ LoginHandler: select user: ", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	// for invalid password- same error msg as invalid pw to prevent user enumeration attacks
	if !auth.CheckPassword(userPasswordHash, c.Password) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	// all good, so make the token for the user
	token, err := auth.CreateToken(user.ID, h.JWTSecret)
	if err != nil {
		log.Println("error @ LoginHandler: create token", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
}

// GET /api/auth/me: returns the logged-in user.
func (h *Handler) MeHandler(w http.ResponseWriter, r *http.Request) {
	// checks that the user ID is valid 
	id, ok := userIDFrom(r)
	if !ok {
		log.Println("error @ MeHandler : userIDForm method returns 'false' for variable: ok ")
		writeError(w, http.StatusUnauthorized, "missing or invalid token")
		return
	}


	var user models.User
	// all security checks passed, find the user in the db and save it into 'user'
	err := h.DB.QueryRow(r.Context(),
		`SELECT id, username, created_at, is_admin FROM users WHERE id = $1`,
	id).Scan(&user.ID, &user.Username, &user.CreatedAt, &user.IsAdmin)

	// valid token but user doesn't exist in db (maybe deleted)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusUnauthorized, "user no longer exists")
		return
	} 

	// other errors, likely internal server error
	if err != nil {
		log.Println("error @ MeHandler : QueryRow returns an error that is not a ErrNoRows error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, user)
}
