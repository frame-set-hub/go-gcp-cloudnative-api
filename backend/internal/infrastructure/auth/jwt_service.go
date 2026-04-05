package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
)

type JWTService struct {
	secret []byte
	expiry time.Duration
}

func NewJWTService(secret string, expiry time.Duration) *JWTService {
	return &JWTService{secret: []byte(secret), expiry: expiry}
}

var _ usecase.JWTService = (*JWTService)(nil)

type claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func (j *JWTService) GenerateToken(userID uuid.UUID, email string) (string, error) {
	now := time.Now().UTC()
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.expiry)),
		},
	})
	return t.SignedString(j.secret)
}

func (j *JWTService) ValidateToken(tokenStr string) (uuid.UUID, string, error) {
	t, err := jwt.ParseWithClaims(tokenStr, &claims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return j.secret, nil
	})
	if err != nil || !t.Valid {
		return uuid.Nil, "", errors.New("invalid token")
	}
	c, ok := t.Claims.(*claims)
	if !ok || c.Subject == "" {
		return uuid.Nil, "", errors.New("invalid claims")
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return uuid.Nil, "", err
	}
	return id, c.Email, nil
}
