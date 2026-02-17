package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/malachi190/proxy-creds-backend/internal/database/db"
	"github.com/malachi190/proxy-creds-backend/internal/middlewares"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
	"github.com/malachi190/proxy-creds-backend/pkg/utils"
	"github.com/malachi190/proxy-creds-backend/pkg/validator"
)

type ProxyHandler struct {
	repos *repositories.Repositories
}

func NewProxyHandler(repos *repositories.Repositories) *ProxyHandler {
	return &ProxyHandler{repos: repos}
}

type createProxyRequest struct {
	Name               string `json:"name" validate:"required"`
	TargetURL          string `json:"target_url" validate:"required,url"`
	CostPerRequestKobo int32  `json:"cost_per_request_kobo" validate:"required,min=100"`
	RateLimitRps       int32  `json:"rate_limit_rps" validate:"required"`
	DocumentationUrl   string `json:"documentation_url"`
}

func (h *ProxyHandler) CreateProxy(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := middlewares.UserFromContext(ctx)

	if !ok {
		appErrorResponse(w, errors.NewUnauthorizedError(""))
		return
	}

	var req createProxyRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.repos.Logger.Error().Err(err).Msg("json decode error")
		appErrorResponse(w, errors.NewBadRequestError("invalid json"))
		return
	}

	// validate request
	if err := validator.ValidateStruct(&req); err != nil {
		appErrorResponse(w, errors.NewValidationError(err.Error()))
		return
	}

	proxy, err := h.repos.Queries.CreateProxy(ctx, db.CreateProxyParams{
		OwnerID:            utils.UUIDToPgtype(claims.UserID),
		Name:               req.Name,
		TargetUrl:          req.TargetURL,
		CostPerRequestKobo: req.CostPerRequestKobo,
		RateLimitRps:       req.RateLimitRps,
		DocumentationUrl:   &req.DocumentationUrl,
	})

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to create proxy")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	jsonResponse(w, http.StatusOK, proxy)
}

func (h *ProxyHandler) GetProxies(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := middlewares.UserFromContext(ctx)

	if !ok {
		appErrorResponse(w, errors.NewUnauthorizedError(""))
		return
	}

	proxies, err := h.repos.Queries.GetProxiesByOwner(ctx, utils.UUIDToPgtype(claims.UserID))

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to get proxies")
		appErrorResponse(w, errors.NewNotFoundError("invalid user"))
		return
	}

	jsonResponse(w, http.StatusOK, proxies)
}

func (h *ProxyHandler) GetProxy(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	proxyIdStr := chi.URLParam(r, "id")

	// parse to pgtype.UUID
	var proxyID pgtype.UUID

	err := proxyID.Scan(proxyIdStr)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("proxy error")
		appErrorResponse(w, errors.NewBadRequestError("invalid proxyID"))
		return
	}

	proxy, err := h.repos.Queries.GetProxyByID(ctx, proxyID)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to get proxy")
		appErrorResponse(w, errors.NewNotFoundError("proxy not found"))
		return
	}

	// verify ownership
	claims, _ := middlewares.UserFromContext(ctx)

	ownerID, _ := utils.PgtypeToUUID(proxy.OwnerID)

	if claims.UserID != ownerID {
		appErrorResponse(w, errors.NewBadRequestError("not your proxy"))
		return
	}

	jsonResponse(w, http.StatusOK, proxy)
}

type updateProxyRequest struct {
	Name               *string `json:"name,omitempty" validate:"omitempty"`
	TargetURL          *string `json:"target_url,omitempty" validate:"omitempty,url"`
	CostPerRequestKobo *int32  `json:"cost_per_request_kobo,omitempty" validate:"omitempty"`
	RateLimitRps       *int32  `json:"rate_limit_rps,omitempty" validate:"omitempty"`
	DocumentationUrl   *string `json:"documentation_url,omitempty"`
	IsActive           *bool   `json:"is_active,omitempty"`
}

func (h *ProxyHandler) UpdateProxy(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	proxyIdStr := chi.URLParam(r, "id")

	proxyID, err := utils.StringToPgtype(proxyIdStr)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("proxy error")
		appErrorResponse(w, errors.NewBadRequestError("invalid proxyID"))
		return
	}

	// Verify ownership
	proxy, err := h.repos.Queries.GetProxyByID(ctx, proxyID)
	if err != nil {
		appErrorResponse(w, errors.NewNotFoundError("proxy not found"))
		return
	}

	claims, _ := middlewares.UserFromContext(ctx)

	if proxy.OwnerID != utils.UUIDToPgtype(claims.UserID) {
		appErrorResponse(w, errors.NewForbiddenError("not your proxy"))
		return
	}

	var req updateProxyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.repos.Logger.Error().Err(err).Msg("invalid json")
		appErrorResponse(w, errors.NewBadRequestError("invalid json"))
		return
	}

	if err := validator.ValidateStruct(&req); err != nil {
		appErrorResponse(w, errors.NewBadRequestError(err.Error()))
		return
	}

	// Build update params (only update provided fields)
	params := db.UpdateProxyParams{
		ID:                 proxyID,
		Name:               proxy.Name,
		TargetUrl:          proxy.TargetUrl,
		CostPerRequestKobo: proxy.CostPerRequestKobo,
		RateLimitRps:       proxy.RateLimitRps,
		DocumentationUrl:   proxy.DocumentationUrl,
		IsActive:           proxy.IsActive,
	}

	if req.Name != nil {
		params.Name = *req.Name
	}
	if req.TargetURL != nil {
		params.TargetUrl = *req.TargetURL
	}
	if req.CostPerRequestKobo != nil {
		params.CostPerRequestKobo = *req.CostPerRequestKobo
	}
	if req.RateLimitRps != nil {
		params.RateLimitRps = *req.RateLimitRps
	}
	if req.DocumentationUrl != nil {
		params.DocumentationUrl = req.DocumentationUrl
	}
	if req.IsActive != nil {
		params.IsActive = *req.IsActive
	}

	updated, err := h.repos.Queries.UpdateProxy(ctx, params)
	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to update proxy")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	jsonResponse(w, http.StatusOK, updated)
}

func (h *ProxyHandler) DeleteProxy(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	proxyIdStr := chi.URLParam(r, "id")

	// parse to pgtype.UUID
	proxyID, err := utils.StringToPgtype(proxyIdStr)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("proxy error")
		appErrorResponse(w, errors.NewBadRequestError("invalid proxyID"))
		return
	}

	// Verify ownership
	proxy, err := h.repos.Queries.GetProxyByID(ctx, proxyID)
	if err != nil {
		appErrorResponse(w, errors.NewNotFoundError("proxy"))
		return
	}

	claims, _ := middlewares.UserFromContext(ctx)
	if proxy.OwnerID != utils.UUIDToPgtype(claims.UserID) {
		appErrorResponse(w, errors.NewForbiddenError("not your proxy"))
		return
	}

	err = h.repos.Queries.DeleteProxy(ctx, proxyID)
	if err != nil {
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
