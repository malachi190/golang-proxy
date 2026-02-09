package handlers

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
)

type HealthHandler struct {
	repos *repositories.Repositories
}

func NewHealthHandler(repos *repositories.Repositories) *HealthHandler {
	return &HealthHandler{
		repos: repos,
	}
}

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	// check database
	ctx := r.Context()

	if err := h.repos.DB.(*pgxpool.Pool).Ping(ctx); err != nil {
		h.repos.Logger.Error().Err(err).Msg("database ping failed")
		errorResponse(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	// check redis
	if err := h.repos.Redis.Ping(ctx).Err(); err != nil {
		h.repos.Logger.Error().Err(err).Msg("redis ping failed")
		errorResponse(w, http.StatusServiceUnavailable, "redis unavailable")
		return
	}

	jsonResponse(w, http.StatusOK, map[string]string{
		"message": "Status OK!",
	})
}
