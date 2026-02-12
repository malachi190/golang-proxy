package middlewares

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/malachi190/proxy-creds-backend/internal/database/db"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
)

type RateLimitMiddleware struct {
	repos *repositories.Repositories
}

func NewRateLimitMiddleware(repos *repositories.Repositories) *RateLimitMiddleware {
	return &RateLimitMiddleware{repos: repos}
}

func (m *RateLimitMiddleware) RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Context().Value("api_key").(db.GetActiveAPIKeyByHashRow)

		allowed := m.checkRateLimit(r.Context(), apiKey.ID, apiKey.RateLimitRps)

		if !allowed {
			errors.ErrRateLimitExceeded().HTTPError(w)
			return 
		}

		next.ServeHTTP(w, r)
	})
}

func (m *RateLimitMiddleware) checkRateLimit(ctx context.Context, apiKeyID pgtype.UUID, limit int32) bool {
	// count requests in current minutes
	window := time.Now().Unix() / 60
	key := fmt.Sprintf("limit:%s:%d", apiKeyID, window)

	count, _ := m.repos.Redis.Incr(ctx, key).Result()

	if count == 1 {
		m.repos.Redis.Expire(ctx, key, 2*time.Minute)
	}

	return count <= int64(limit)
}
