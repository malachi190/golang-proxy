package middlewares

import (
	"context"
	"net/http"

	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
	"golang.org/x/crypto/bcrypt"
)

type ApiKeyMiddleware struct {
	repos *repositories.Repositories
}

func NewApiKeyMiddleware(repos *repositories.Repositories) *ApiKeyMiddleware {
	return &ApiKeyMiddleware{repos: repos}
}

// ApiKeyAuth:Middleware extracts and validates api key
func (m *ApiKeyMiddleware) ApiKeyAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")

		if key == "" {
			errors.ErrInvalidAPIKey().HTTPError(w)
			return
		}

		apiKey, err := m.repos.Queries.GetActiveAPIKeyByHash(r.Context(), hashKey(key))

		if err != nil {
			errors.ErrInvalidAPIKey().HTTPError(w)
			return
		}

		// store in context
		ctx := context.WithValue(r.Context(), "api_key", apiKey)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func hashKey(key string) string {
	// hash the key using bcrypt
	str, err := bcrypt.GenerateFromPassword([]byte(key), bcrypt.DefaultCost)

	if err != nil {
		return ""
	}

	return string(str)
}
