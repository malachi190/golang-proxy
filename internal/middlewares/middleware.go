package middlewares

import (
	"github.com/malachi190/proxy-creds-backend/internal/config"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/internal/services"
)

type Middleware struct {
	AuthMiddleware        *AuthMiddleware
	ApiKeyMiddleware      *ApiKeyMiddleware
	RateLimitMiddleware   *RateLimitMiddleware
	CreditCheckMiddleware *CreditCheckMiddleware
	CorsMiddleware        *CorsMiddleware
}

func NewMiddleware(cfg *config.Config, repos *repositories.Repositories, service *services.Service) *Middleware {
	return &Middleware{
		AuthMiddleware:        NewAuthMiddleware(cfg),
		ApiKeyMiddleware:      NewApiKeyMiddleware(repos),
		RateLimitMiddleware:   NewRateLimitMiddleware(repos),
		CreditCheckMiddleware: NewCreditCheckMiddleware(repos, service.Credit),
		CorsMiddleware:        NewCorsMiddleware(repos),
	}
}
