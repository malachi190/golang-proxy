package services

import (
	"github.com/malachi190/proxy-creds-backend/internal/config"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
)

type Service struct {
	Credit *CreditService
	Auth *AuthService
	Stripe *StripeService
}

func NewService(repos *repositories.Repositories, cfg *config.Config) *Service {
	return &Service{
		Credit: NewCreditService(repos),
		Auth: NewAuthService(cfg.JWTSecret),
		Stripe: NewStripeService(cfg),
	}
}
