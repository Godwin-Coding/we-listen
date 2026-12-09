package models

import "time"

// this is the struct that is sent to the client, so we cannot show them the hashwed password
type User struct {
	ID int `json:"id"`
	Username string `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	IsAdmin bool `json:"is_admin"`
}
