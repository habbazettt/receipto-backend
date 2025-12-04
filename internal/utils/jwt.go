package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken creates a JWT with claims: sub (user id string), role, exp.
// secret: your application's JWT secret.
// expiry: duration token is valid (e.g., 24*time.Hour).
func GenerateToken(secret string, userID interface{}, role string, expiry time.Duration) (string, error) {
	sub := fmt.Sprintf("%v", userID)
	claims := jwt.MapClaims{
		"sub":  sub,
		"role": role,
		"exp":  time.Now().Add(expiry).Unix(),
		"iat":  time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
