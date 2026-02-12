package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/malachi190/proxy-creds-backend/internal/config"
	"github.com/malachi190/proxy-creds-backend/internal/database"
	"github.com/malachi190/proxy-creds-backend/internal/handlers"
	"github.com/malachi190/proxy-creds-backend/internal/middlewares"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/internal/router"
	"github.com/malachi190/proxy-creds-backend/internal/services"
	"github.com/malachi190/proxy-creds-backend/pkg/logger"
)

func main() {
	// Load config
	cfg := config.Load()

	// setup logger
	appLogger := logger.New(logger.Config{
		Environment: cfg.Environment,
		LogDirectory: cfg.LogDirectory,
		ConsoleEnabled: cfg.Environment == "development",
	})

	// Connect to postgres
	pg, err := database.New(cfg.DatabaseURL)

	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	log.Println("connected to database")

	// Connect to redis
	redis, err := database.NewRedis(cfg.RedisURL)

	if err != nil {
		log.Fatalf("Failed to connect to redis: %v", err)
	}
	log.Println("redis connected")

	// setup repositories
	repos := repositories.New(pg.Pool, redis.Client, *appLogger, cfg)

	// services
	service := services.NewService(repos, cfg)

	// handlers
	handlers := handlers.NewHandler(repos, service, cfg)

	// middlewares
	middleware := middlewares.NewMiddleware(cfg, repos, service) 

	// graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	r := router.NewRouter(handlers, middleware, cfg)

	srv := &http.Server{
		Addr:         ":" + strconv.Itoa(cfg.PORT),
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// start server in goroutine
	go func() {
		appLogger.Info().Str("address", srv.Addr).Msg("HTTP server started")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("HTTP server error: %w", err)
		}
	}()

	// wait for shutdown signal
	<-ctx.Done()
	log.Println("Shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	// Close connections in reverse order
	redis.Close()
	pg.Close()

	log.Println("Server stopped")
}
