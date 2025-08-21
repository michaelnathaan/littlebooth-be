package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port            string
	DatabaseURL     string
	RenderBaseURL   string
	WebhookSecret   string // for payment webhook signature (HMAC or token)
	XenditAPIKey    string // optional: if integrating real Xendit later
	AppBaseURL      string // used for building absolute URLs
	SSEPingInterval time.Duration
}

func Load() Config {
	_ = godotenv.Load()
	cfg := Config{
		Port:            get("PORT", "8080"),
		DatabaseURL:     must("DATABASE_URL"),
		RenderBaseURL:   get("RENDER_BASE_URL", "http://localhost:9000"),
		WebhookSecret:   get("WEBHOOK_SECRET", "dev-secret"),
		XenditAPIKey:    get("XENDIT_API_KEY", ""),
		AppBaseURL:      get("APP_BASE_URL", "http://localhost:8080"),
		SSEPingInterval: 20 * time.Second,
	}
	return cfg
}

func get(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func must(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing env %s", k)
	}
	return v
}
