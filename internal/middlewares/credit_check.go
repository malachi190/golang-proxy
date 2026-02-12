package middlewares

import (
	"net/http"

	"github.com/malachi190/proxy-creds-backend/internal/database/db"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/internal/services"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
)


type CreditCheckMiddleware struct {
	repos *repositories.Repositories
	credit *services.CreditService
}

func NewCreditCheckMiddleware(repos *repositories.Repositories, credit *services.CreditService) *CreditCheckMiddleware {
	return &CreditCheckMiddleware{repos: repos, credit: credit}
}

func (m *CreditCheckMiddleware) CreditCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Context().Value("api_key").(db.GetActiveAPIKeyByHashRow)

		if !m.credit.HasSufficientBalance(r.Context(), apiKey.OwnerID, int64(apiKey.CostPerRequestKobo)) {
			errors.ErrInsufficientFunds().HTTPError(w)
			return
		}

		next.ServeHTTP(w, r)
	})
}