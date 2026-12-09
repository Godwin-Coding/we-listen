package auth

import (
	"golang.org/x/crypto/bcrypt"
)

// turns a plain password into a bcrypt hash
func HashPassword(pw string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(hash), err
}

// takes hash and pw as strings. CompareHashAndPassword takes the two as bytes and compares them
// if same, no error, so nil is returned
// comparing with nil can return whether or not there was a match btwn the two 
func CheckPassword(hash string, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}
