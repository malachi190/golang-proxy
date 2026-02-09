package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/malachi190/proxy-creds-backend/internal/middlewares"
	"github.com/malachi190/proxy-creds-backend/internal/services"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
)

type CreditHandler struct {
	crs *services.CreditService
}

func NewCreditHandler(crs *services.CreditService) *CreditHandler {
	return &CreditHandler{crs: crs}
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
	accountID, err := getAccountIdFromContext(r)

	if err != nil {
		appErrorResponse(w, errors.NewUnauthorizedError(""))
		return
	}

	balance, err := h.crs.GetBalance(r.Context(), accountID)

	if err != nil {
		appErrorResponse(w, err)
		return
	}

	jsonResponse(w, http.StatusOK, balaceResponse{Balance: balance})
}

func (h *CreditHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	accountID, err := getAccountIdFromContext(r)

	if err != nil {
		appErrorResponse(w, errors.NewUnauthorizedError(""))
		return
	}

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

	transactions, err := h.crs.GetTransactionHistory(r.Context(), accountID, limit, offset)

	if err != nil {
		appErrorResponse(w, err)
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

func getAccountIdFromContext(r *http.Request) (pgtype.UUID, error) {
	claims, ok := middlewares.UserFromContext(r.Context())

	if !ok {
		return pgtype.UUID{}, fmt.Errorf("user not found in context")
	}

	return claims.UserID, nil
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
