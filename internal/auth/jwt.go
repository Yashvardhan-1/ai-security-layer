package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims represents JWT claims structure
type JWTClaims struct {
	UserID     string            `json:"user_id"`
	Roles      []string          `json:"roles"`
	Attributes map[string]string `json:"attributes"`
	jwt.RegisteredClaims
}

// CreateJWT creates a JWT token for testing purposes
func CreateJWT(userID string, roles []string, attributes map[string]string, secret string, expiry time.Duration) (string, error) {
	claims := JWTClaims{
		UserID:     userID,
		Roles:      roles,
		Attributes: attributes,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "ai-security-layer",
			Subject:   userID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}