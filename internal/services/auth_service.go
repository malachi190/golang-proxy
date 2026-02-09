package services

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/malachi190/proxy-creds-backend/internal/database/db"
)

type AuthService struct {
	jwtSecret string
}

func NewAuthService(secret string) *AuthService {
	return &AuthService{jwtSecret: secret}
}

type UserClaims struct {
	UserID   pgtype.UUID `json:"user_id"`
	Email    string      `json:"email"`
	GithubID string      `json:"github_id"`
	*jwt.RegisteredClaims
}

func (s *AuthService) GenerateToken(user db.User) (string, error) {
	claims := UserClaims{
		UserID:   user.ID,
		Email:    user.Email,
		GithubID: *user.GithubID,
		RegisteredClaims: &jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}
