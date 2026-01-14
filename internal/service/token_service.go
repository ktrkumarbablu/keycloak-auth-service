package service

import (
	"errors"
	"time"

	"ktrkumarbablu/keycloakauthservice/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

type TokenService interface {
	GenerateToken(userID, username, email string, roles []string) (string, error)
	ValidateToken(tokenString string) (*jwt.MapClaims, error)
}

type tokenService struct {
	config *config.Config
}

func NewTokenService(cfg *config.Config) TokenService {
	return &tokenService{config: cfg}
}

func (s *tokenService) GenerateToken(userID, username, email string, roles []string) (string, error) {
	claims := jwt.MapClaims{
		"sub":      userID,
		"username": username,
		"email":    email,
		"roles":    roles,
		"iss":      "go-auth-service",
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(24 * time.Hour).Unix(), // 1 day expiration
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTSecret))
}

func (s *tokenService) ValidateToken(tokenString string) (*jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.config.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return &claims, nil
	}

	return nil, errors.New("invalid token")
}
