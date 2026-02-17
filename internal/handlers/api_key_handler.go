package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/malachi190/proxy-creds-backend/internal/database/db"
	"github.com/malachi190/proxy-creds-backend/internal/middlewares"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
	"github.com/malachi190/proxy-creds-backend/pkg/utils"
	"github.com/malachi190/proxy-creds-backend/pkg/validator"
)

type ApiKeyHandler struct {
	repos *repositories.Repositories
}

func NewApiKeyHandler(repos *repositories.Repositories) *ApiKeyHandler {
	return &ApiKeyHandler{repos: repos}
}

type createKeyRequest struct {
	ProxyID string `json:"proxy_id" validate:"required"`
	Name    string `json:"name" validate:"max=100"`
}

type createKeyResponse struct {
	Key       string `json:"key"` // full key, to be shown once
	ID        string `json:"id"`
	Prefix    string `json:"prefix"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func (h *ApiKeyHandler) CreateKey(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := middlewares.UserFromContext(ctx)

	if !ok {
		appErrorResponse(w, errors.NewUnauthorizedError(""))
		return
	}

	var req createKeyRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		appErrorResponse(w, errors.NewBadRequestError("invalid json"))
		return
	}

	if err := validator.ValidateStruct(&req); err != nil {
		appErrorResponse(w, errors.NewValidationError("validation error"))
		return
	}

	// verify proxy belongs to user
	proxyID, err := uuid.Parse(req.ProxyID)

	if err != nil {
		appErrorResponse(w, errors.NewBadRequestError("invalid proxyID"))
		return
	}

	proxy, err := h.repos.Queries.GetProxyByID(ctx, utils.UUIDToPgtype(proxyID))

	ownerID, _ := utils.PgtypeToUUID(proxy.OwnerID)

	if err != nil || ownerID != claims.UserID {
		appErrorResponse(w, errors.NewNotFoundError("proxy not found"))
		return
	}

	// generate key: pk_live_ + 32 characters
	randomStr, err := utils.GenerateRandomeString(32)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to generate key string")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	fullKey := "pk_live_" + randomStr
	prefix := fullKey[:12] // slice first 11 characters of the string

	// hash key for storage
	hashKey := hash(fullKey)

	// store in db
	apiKey, err := h.repos.Queries.CreateAPIKey(ctx, db.CreateAPIKeyParams{
		ProxyID:   utils.UUIDToPgtype(proxyID),
		KeyHash:   hashKey,
		KeyPrefix: prefix,
		Name:      &req.Name,
	})

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to create api key")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	jsonResponse(w, http.StatusOK, createKeyResponse{
		Key:       fullKey,
		ID:        apiKey.ID.String(),
		Prefix:    prefix,
		Name:      req.Name,
		CreatedAt: apiKey.CreatedAt.Time.Format(time.RFC3339),
	})
}

func (h *ApiKeyHandler) ListKeys(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// get procyID from request param
	proxyIdStr := r.URL.Query().Get("proxy_id")

	if proxyIdStr == "" {
		appErrorResponse(w, errors.NewBadRequestError("proxyID is required"))
		return
	}

	proxyID, err := utils.StringToPgtype(proxyIdStr)

	if err != nil {
		appErrorResponse(w, errors.NewBadRequestError("invalid proxyID"))
		return
	}

	keys, err := h.repos.Queries.GetAPIKeysByProxy(ctx, proxyID)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("apikey error")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	jsonResponse(w, http.StatusOK, keys)
}

func (h *ApiKeyHandler) RevokeKey(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	keyIdStr := chi.URLParam(r, "id")

	apiKeyID, err := utils.StringToPgtype(keyIdStr)

	if err != nil {
		appErrorResponse(w, errors.NewBadRequestError("invalid apiKeyID"))
		return
	}

	err = h.repos.Queries.RevokeAPIKey(ctx, apiKeyID)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("apikey error")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
