package handlers

import (
	"github.com/malachi190/proxy-creds-backend/internal/config"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/internal/services"
)

type Handler struct {
	Health  *HealthHandler
	Credit  *CreditHandler
	Auth    *AuthHandler
	Webhook *WebhookHandler
	Gateway *GatewayHandler
	ApiKey  *ApiKeyHandler
	Proxy   *ProxyHandler
}

func NewHandler(repos *repositories.Repositories, service *services.Service, cfg *config.Config) *Handler {
	return &Handler{
		Health:  NewHealthHandler(repos),
		Credit:  NewCreditHandler(repos, service.Credit, service.Stripe),
		Auth:    NewAuthHandler(repos, service.Auth, cfg),
		Webhook: NewWebhookHandler(repos, service.Stripe, service.Credit),
		Gateway: NewGatewayHandler(repos, service.Credit, service.Stripe),
		ApiKey:  NewApiKeyHandler(repos),
		Proxy:   NewProxyHandler(repos),
	}
}
