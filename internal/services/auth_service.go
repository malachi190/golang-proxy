package services

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/malachi190/proxy-creds-backend/internal/database/db"
)

type AuthService struct {
	jwtSecret string
}

func NewAuthService(secret string) *AuthService {
	return &AuthService{jwtSecret: secret}
}

type UserClaims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	*jwt.RegisteredClaims
}

func (s *AuthService) GenerateToken(user db.User) (string, error) {
	// convert pgtype.UUID to uuid
	userID, err := uuid.FromBytes(user.ID.Bytes[:])

	if err != nil {
		return "", fmt.Errorf("invalid user ID: %w", err)
	}

	claims := UserClaims{
		UserID: userID,
		Email:  user.Email,
		RegisteredClaims: &jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}
