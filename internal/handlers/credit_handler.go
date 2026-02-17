package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/malachi190/proxy-creds-backend/internal/middlewares"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/internal/services"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
	"github.com/malachi190/proxy-creds-backend/pkg/utils"
	"github.com/malachi190/proxy-creds-backend/pkg/validator"
)

type CreditHandler struct {
	repos  *repositories.Repositories
	credit *services.CreditService
	stripe *services.StripeService
}

func NewCreditHandler(repos *repositories.Repositories, credit *services.CreditService, stripe *services.StripeService) *CreditHandler {
	return &CreditHandler{
		repos:  repos,
		credit: credit,
		stripe: stripe,
	}
}

type balaceResponse struct {
	Balance int64 `json:"balance"`
}

type historyResponse struct {
	Transactions []transactionResponse `json:"transactions"`
	Total        int                   `json:"total"`
}

type transactionResponse struct {
	ID          string `json:"id"`
	AmountKobo  int    `json:"amount_kobo"`
	Type        string `json:"type"`
	ReferenceID string `json:"reference_id,omitempty"`
	Description string `json:"description,omitempty"`
	CreatedAt   string `json:"created_at"`
}

func (h *CreditHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := middlewares.UserFromContext(ctx)

	if !ok {
		appErrorResponse(w, errors.NewUnauthorizedError(""))
		return
	}

	accountID := claims.UserID

	balance, err := h.credit.GetBalance(r.Context(), utils.UUIDToPgtype(accountID))

	if err != nil {
		appErrorResponse(w, err)
		return
	}

	jsonResponse(w, http.StatusOK, balaceResponse{Balance: balance})
}

func (h *CreditHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := middlewares.UserFromContext(ctx)

	if !ok {
		appErrorResponse(w, errors.NewUnauthorizedError(""))
		return
	}

	accountID := claims.UserID

	// parse pagination
	limit := int32(10)
	offset := int32(0)

	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = int32(parsed)
		}
	}

	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = int32(parsed)
		}
	}

	transactions, err := h.credit.GetTransactionHistory(r.Context(), utils.UUIDToPgtype(accountID), limit, offset)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to get transaction history")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	response := historyResponse{
		Transactions: make([]transactionResponse, len(transactions)),
		Total:        len(transactions),
	}

	for i, e := range transactions {
		response.Transactions[i] = transactionResponse{
			ID:          e.ID.String(),
			AmountKobo:  int(e.AmountKobo),
			Type:        e.EntryType,
			ReferenceID: derefStr(e.ReferenceID),
			Description: derefStr(e.Description),
		}
	}

	jsonResponse(w, http.StatusOK, response)
}

type createCheckoutRequest struct {
	AmountKobo int64 `json:"amount_kobo" validate:"required,min=5000,max=5000000"` // ₦50 to ₦5000
}

type createCheckoutResponse struct {
	SessionID string `json:"session_id"`
	URL       string `json:"url"`
	Credits   int64  `json:"credits"`
}

func (h *CreditHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := middlewares.UserFromContext(ctx)

	if !ok {
		appErrorResponse(w, errors.NewUnauthorizedError(""))
		return
	}

	var req createCheckoutRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to decode json")
		appErrorResponse(w, errors.NewBadRequestError("invalid json"))
		return
	}

	if err := validator.ValidateStruct(&req); err != nil {
		h.repos.Logger.Error().Err(err).Msg("validation error")
		appErrorResponse(w, errors.NewValidationError("validation error"))
		return
	}

	// get user email from claims
	email := claims.Email

	// get users credit account using account ID
	creditAccount, err := h.repos.Queries.GetCreditAccountByUserID(ctx, utils.UUIDToPgtype(claims.UserID))

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to fetch credit account")
		appErrorResponse(w, errors.NewNotFoundError("credit account"))
		return
	}

	session, err := h.stripe.CreateCheckoutSession(creditAccount.ID.String(), req.AmountKobo, email)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("stripe error")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	jsonResponse(w, http.StatusOK, createCheckoutResponse{
		SessionID: session.ID,
		URL:       session.URL,
		Credits:   h.stripe.CalculateCredits(req.AmountKobo),
	})
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
