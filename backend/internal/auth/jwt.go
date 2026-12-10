package auth

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// CreateToken returns a signed JWT for userID that expires in 24h
func CreateToken(userID int, secret []byte) (string, error) {
	claims := jwt.MapClaims{ //claims are the data inside the token
		"sub": strconv.Itoa(userID), // who this token is about
		"exp": time.Now().Add(24 * time.Hour).Unix(), //Unix() turns time into seconds since 1970, which is how jwt stores time
	}
	// HS256 signs the token with our secret
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) 
	return token.SignedString(secret)
}

// ParseToken checks the token's signature and expiry and returns the user id inside it.
func ParseToken(tokenStr string, secret []byte) (int, error) {
	token, err := jwt.Parse(
		tokenStr,
		func(t *jwt.Token)(any, error) { return secret, nil }, //which key to verify the token with
		jwt.WithValidMethods([]string{"HS256"}), //only accepts tokens the way you sign them; tokens without header from attackers not allowed
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		// bad singature, expired, malformed token
		return 0, err
	}

	sub, err := token.Claims.GetSubject() // reads sub in CreateToken in the same file
	if err != nil {
		return 0, err
	}

	return strconv.Atoi(sub)
}
