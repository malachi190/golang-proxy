package router

import (
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/malachi190/proxy-creds-backend/internal/config"
	"github.com/malachi190/proxy-creds-backend/internal/handlers"
	"github.com/malachi190/proxy-creds-backend/internal/middlewares"
)

func NewRouter(handler *handlers.Handler, appMiddleware *middlewares.Middleware, cfg *config.Config) chi.Router {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(appMiddleware.CorsMiddleware.CORS([]string{
		cfg.Origins.Local,
		cfg.Origins.Production,
	}))
	r.Use(middleware.Timeout(30 * time.Second))

	// Health check
	r.Get("/health", handler.Health.Check)

	// Auth routes
	r.Route("/api/auth", func(r chi.Router) {
		r.Get("/login", handler.Auth.Login)
		r.Get("/callback", handler.Auth.Callback)
	})

	// Webhooks
	r.Post("/webhooks/stripe", handler.Webhook.HandleStripeWebhook)

	// Protected routes
	r.Group(func(r chi.Router) {
		// Auth middleware
		r.Use(appMiddleware.AuthMiddleware.JwtAuth)

		// Credit routes
		r.Route("/api/credit", func(r chi.Router) {
			r.Get("/balance", handler.Credit.GetBalance)
			r.Get("/history", handler.Credit.GetHistory)
			r.Post("/checkout", handler.Credit.Checkout)
		})

		// Proxy Gateway
		r.Route("/api/gateway", func(r chi.Router) {
			r.Use(appMiddleware.ApiKeyMiddleware.ApiKeyAuth)
			r.Use(appMiddleware.CreditCheckMiddleware.CreditCheck)
			r.Use(appMiddleware.RateLimitMiddleware.RateLimit)

			r.Handle("/proxy", handler.Gateway.ProxyRequest())
		})

		// ApiKey routes
		r.Route("/api/keys", func(r chi.Router) {
			r.Post("/create", handler.ApiKey.CreateKey)
			r.Get("/fetch", handler.ApiKey.ListKeys)
			r.Delete("/revoke", handler.ApiKey.RevokeKey)
		})

		// Proxy routes
		r.Route("/api/proxy", func(r chi.Router) {
			r.Post("/create", handler.Proxy.CreateProxy)
			r.Get("/all", handler.Proxy.GetProxies)
			r.Get("/{id}", handler.Proxy.GetProxy)
			r.Put("/{id}", handler.Proxy.UpdateProxy)
			r.Delete("/{id}", handler.Proxy.DeleteProxy)
		})
	})

	return r
}
