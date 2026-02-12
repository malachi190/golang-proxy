package middlewares

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/malachi190/proxy-creds-backend/internal/config"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
)

type AuthMiddleware struct {
	cfg *config.Config
}

func NewAuthMiddleware(cfg *config.Config) *AuthMiddleware {
	return &AuthMiddleware{
		cfg: cfg,
	}
}

type contextKey string

const ContextKeyUser = contextKey("user")

type UserClaims struct {
	UserID   pgtype.UUID `json:"user_id"`
	Email    string      `json:"email"`
	GithubID string      `json:"github_id"`
	*jwt.RegisteredClaims
}

func (m *AuthMiddleware) JwtAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			errors.NewUnauthorizedError("authorization header missing").HTTPError(w)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			errors.NewUnauthorizedError("invalid authorization format").HTTPError(w)
			return
		}

		tokenStr := parts[1]

		token, err := jwt.ParseWithClaims(tokenStr, &UserClaims{}, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return []byte(m.cfg.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			errors.NewUnauthorizedError("invalid token").HTTPError(w)
			return
		}

		claims, ok := token.Claims.(*UserClaims)

		if !ok {
			errors.NewUnauthorizedError("invalid claims").HTTPError(w)
			return
		}

		ctx := context.WithValue(r.Context(), ContextKeyUser, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})

}

func UserFromContext(ctx context.Context) (*UserClaims, bool) {
	user, ok := ctx.Value(ContextKeyUser).(*UserClaims)
	return user, ok
}
