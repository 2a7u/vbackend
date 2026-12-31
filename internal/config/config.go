package config

import (
	"fmt"
	"os"
	"strconv"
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
	BackupWorkerURL        string
	BackupIngestToken      string
	AppReleaseVersion      string
	AppReleaseBuild        string
	AppReleaseDate         string
	AppArm64URL            string
	AppArm32URL            string
	AppArm64Size           string
	AppArm64Sha256         string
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
		BackupWorkerURL:        strings.TrimRight(strings.TrimSpace(os.Getenv("BACKUP_WORKER_URL")), "/"),
		BackupIngestToken:      strings.TrimSpace(os.Getenv("BACKUP_INGEST_TOKEN")),
		AppReleaseVersion:      firstEnv("APP_VERSION", "APP_RELEASE_VERSION", "2.0.0"),
		AppReleaseBuild:        firstEnv("APP_BUILD_NUMBER", "APP_RELEASE_BUILD", "10"),
		AppReleaseDate:         getenv("APP_RELEASE_DATE", "2026-12-31"),
		AppArm64URL:            firstEnv("APK_DOWNLOAD_URL", "APP_ARM64_URL", "https://dl.urukiq.com/v2.0.0/venus-pos-v2.0.0-arm64-v8a.apk"),
		AppArm32URL:            firstEnv("APK_DOWNLOAD_URL_ARMV7", "APP_ARM32_URL", "https://dl.urukiq.com/v2.0.0/venus-pos-v2.0.0-armeabi-v7a.apk"),
		AppArm64Size:           formatAPKSize(os.Getenv("APK_FILE_SIZE_BYTES"), getenv("APP_ARM64_SIZE", "24.6 MB")),
		AppArm64Sha256:         firstEnv("APK_SHA256", "APP_ARM64_SHA256", ""),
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

func firstEnv(primary, secondary, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(primary)); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv(secondary)); v != "" {
		return v
	}
	return fallback
}

func formatAPKSize(rawBytes, fallback string) string {
	b, err := strconv.ParseInt(strings.TrimSpace(rawBytes), 10, 64)
	if err != nil || b <= 0 {
		return fallback
	}
	return fmt.Sprintf("%.1f MB", float64(b)/(1024*1024))
}
