package router

import (
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/malachi190/proxy-creds-backend/internal/handlers"
	"github.com/malachi190/proxy-creds-backend/internal/middlewares"
)

func NewRouter(handler *handlers.Handler, secret string) chi.Router {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// Health check
	r.Get("/health", handler.Health.Check)

	// Auth routes
	r.Route("/api/auth", func(r chi.Router) {
		r.Get("/login", handler.Auth.Login)
		r.Get("/callback", handler.Auth.Callback)
	})

	// Protected routes
	r.Group(func(r chi.Router) {
		// Auth middleware
		r.Use(middlewares.JwtAuth(secret))

		// Credit routes
		r.Route("/api/credit", func(r chi.Router) {
			r.Get("/balance", handler.Credit.GetBalance)
			r.Get("/history", handler.Credit.GetHistory)
		})

		// Gateway routes

		// Admin routes

		// Webhooks
	})

	return r
}
