package handlers

import (
	"github.com/malachi190/proxy-creds-backend/internal/config"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/internal/services"
)

type Handler struct {
	Health *HealthHandler
	Credit *CreditHandler
	Auth   *AuthHandler
}

func NewHandler(repos *repositories.Repositories, service *services.Service, cfg *config.Config) *Handler {
	return &Handler{
		Health: NewHealthHandler(repos),
		Credit: NewCreditHandler(service.Credit),
		Auth:   NewAuthHandler(repos, service.Auth, cfg),
	}
}
