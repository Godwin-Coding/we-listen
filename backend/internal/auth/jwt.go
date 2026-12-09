package auth

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// returns a signed JWT for userID that expires in 24h
func CreateToken(userID int, secret []byte) (string, error) {
	claims := jwt.MapClaims{ //claims are the data inside the token
		"sub": strconv.Itoa(userID), // who this token is about
		"exp": time.Now().Add(24 * time.Hour).Unix(), //Unix() turns time into seconds since 1970, which is how jwt stores time
	}
	// HS256 signs the token with our secret
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) 
	return token.SignedString(secret)
}
