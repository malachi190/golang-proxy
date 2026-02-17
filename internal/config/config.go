package config

import (
	"log"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type AllowedOrigins struct {
	Local      string `koanf:"local" validate:"required"`
	Production string `koanf:"production" validate:"required"`
}

type Config struct {
	PORT                  int            `koanf:"PORT" validate:"required"`
	Environment           string         `koanf:"ENV" validate:"oneof=development staging production"`
	DatabaseURL           string         `koanf:"DATABASE_URL" validate:"required,url"`
	RedisURL              string         `koanf:"REDIS_URL" validate:"required,url"`
	StripeSecretKey       string         `koanf:"STRIPE_SECRET_KEY" validate:"required"`
	StripeWebhookSecret   string         `koanf:"STRIPE_WEBHOOK_SECRET" validate:"required"`
	JWTSecret             string         `koanf:"JWT_SECRET" validate:"required,min=32"`
	KeySalt               string         `koanf:"API_KEY_SALT" validate:"required"`
	EnableDetailedLogging bool           `koanf:"ENABLE_DETAILED_LOGGING" default:"false"`
	LogDirectory          string         `koanf:"LOG_DIRECTORY" default:"./logs"`
	GithubClientID        string         `koanf:"GITHUB_CLIENT_ID" validate:"required"`
	GithubClientSecret    string         `koanf:"GITHUB_CLIENT_SECRET" validate:"required"`
	Origins               AllowedOrigins `koanf:"ORIGIN"`
}

func Load() *Config {
	_ = godotenv.Load()

	k := koanf.New(".")

	// Load env file
	if err := k.Load(file.Provider(".env"), dotenv.Parser()); err != nil {
		log.Printf("[config] .env file not found or error loading: %v", err)
	}

	// Load environment variables
	if err := k.Load(env.Provider("", ".", func(s string) string {
		return strings.Replace(strings.ToLower(s), "_", ".", -1)
	}), nil); err != nil {
		log.Fatalf("[config] error loading env vars: %v", err)
	}

	var cfg Config

	// Unamrshall into struct
	if err := k.Unmarshal("", &cfg); err != nil {
		log.Fatalf("[config] error unmarshaling config: %v", err)
	}

	// set defaults if empty
	if cfg.PORT == 0 {
		cfg.PORT = 8080
	}

	if cfg.Environment == "" {
		cfg.Environment = "development"
	}

	// Validate
	validate := validator.New()
	if err := validate.Struct(&cfg); err != nil {
		log.Fatalf("[config] validation failed: %v", err)
	}

	return &cfg
}
