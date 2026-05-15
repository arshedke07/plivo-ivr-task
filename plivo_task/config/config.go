package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AuthID          string
	AuthToken       string
	FromNumber      string
	AssociateNumber string
	BaseURL         string
	OTPSecret       string
	Port            string
}

var C Config

func Load() {
	// Load .env if present; ignore error in production (env vars set externally)
	_ = godotenv.Load()

	C = Config{
		AuthID:          mustGet("PLIVO_AUTH_ID"),
		AuthToken:       mustGet("PLIVO_AUTH_TOKEN"),
		FromNumber:      mustGet("PLIVO_FROM_NUMBER"),
		AssociateNumber: mustGet("ASSOCIATE_NUMBER"),
		BaseURL:         mustGet("BASE_URL"),
		OTPSecret:       mustGet("OTP_SECRET"),
		Port:            getOrDefault("PORT", "8080"),
	}
}

func mustGet(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("[config] required env var %q is not set", key)
	}
	return v
}

func getOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
