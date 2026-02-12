package middlewares

import (
	"net/http"

	"github.com/malachi190/proxy-creds-backend/internal/repositories"
)

type CorsMiddleware struct {
	repos *repositories.Repositories
}

func NewCorsMiddleware(repos *repositories.Repositories) *CorsMiddleware {
	return &CorsMiddleware{repos: repos}
}

func (m *CorsMiddleware) CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			// check if origin is allowed
			allowed := false

			for _, o := range allowedOrigins {
				if o == "*" || o == origin {
					allowed = true
					break
				}
			}

			if allowed {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-API-Key")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}

			// handle preflight
			if r.Method == "OPTION" {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
