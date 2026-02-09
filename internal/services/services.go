package services

import "github.com/malachi190/proxy-creds-backend/internal/repositories"

type Service struct {
	Credit *CreditService
	Auth *AuthService
}

func NewService(repos *repositories.Repositories, secret string) *Service {
	return &Service{
		Credit: NewCreditService(repos),
		Auth: NewAuthService(secret),
	}
}
