package services

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"whatsapp-clone/config"
)

func GenerateToken(userID string) (string, error) {

	secret := config.GetJWTSecret()

	if secret == "" {
		return "", errors.New("JWT secret is not configured")
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(secret))
}
