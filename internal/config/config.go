package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config holds runtime settings loaded strictly from environment variables.
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	JWTTTL      time.Duration
	CORSOrigins            string
	VoucherEncryptionKey   string
	ZainCashSecret         string
	ZainCashMerchantID     string
	ZainCashMsisdn         string
	ZainCashAPIURL         string
	ZainCashRedirectURL    string
	AllowZainCashSimulator bool
}

// Load reads and validates required environment configuration.
func Load() (Config, error) {
	cfg := Config{
		Port:                   getenv("PORT", "8080"),
		DatabaseURL:            strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:              strings.TrimSpace(os.Getenv("JWT_SECRET")),
		JWTTTL:                 30 * 24 * time.Hour,
		CORSOrigins:            getenv("CORS_ORIGINS", "*"),
		VoucherEncryptionKey:   strings.TrimSpace(os.Getenv("VOUCHER_ENCRYPTION_KEY")),
		ZainCashSecret:         strings.TrimSpace(os.Getenv("ZAINCASH_SECRET")),
		ZainCashMerchantID:     strings.TrimSpace(os.Getenv("ZAINCASH_MERCHANT_ID")),
		ZainCashMsisdn:         strings.TrimSpace(os.Getenv("ZAINCASH_MSISDN")),
		ZainCashAPIURL:         strings.TrimSpace(os.Getenv("ZAINCASH_API_URL")),
		ZainCashRedirectURL:    strings.TrimSpace(os.Getenv("ZAINCASH_REDIRECT_URL")),
		AllowZainCashSimulator: strings.EqualFold(strings.TrimSpace(os.Getenv("ALLOW_ZAINCASH_SIMULATOR")), "true"),
	}

	if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return cfg, fmt.Errorf("JWT_SECRET is required")
	}
	if len(cfg.JWTSecret) < 16 {
		return cfg, fmt.Errorf("JWT_SECRET must be at least 16 characters")
	}
	if cfg.VoucherEncryptionKey == "" {
		return cfg, fmt.Errorf("VOUCHER_ENCRYPTION_KEY is required")
	}
	if rawTTL := strings.TrimSpace(os.Getenv("JWT_TTL")); rawTTL != "" {
		d, err := time.ParseDuration(rawTTL)
		if err != nil || d <= 0 {
			return cfg, fmt.Errorf("invalid JWT_TTL duration: %q", rawTTL)
		}
		cfg.JWTTTL = d
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
