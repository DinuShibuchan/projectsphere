package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds environment-driven application settings.
type Config struct {
	Port                string
	DBDSN               string
	JWTSecret           string
	JWTExpiryHours      int
	UploadDir           string
	MaxUploadBytes      int64
	CORSOrigins         []string
	SeedSuperAdminEmail string
	SeedSuperAdminPass  string
	SeedSuperAdminName  string
	GinMode             string
}

// Load reads environment variables (and optional .env file) and validates required settings.
func Load() (*Config, error) {
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET environment variable is required")
	}

	dbDSN := strings.TrimSpace(os.Getenv("DB_DSN"))
	if dbDSN == "" {
		return nil, fmt.Errorf("DB_DSN environment variable is required")
	}

	port := getEnvDefault("PORT", "8080")
	uploadDir := getEnvDefault("UPLOAD_DIR", "./uploads")
	ginMode := getEnvDefault("GIN_MODE", "debug")

	expiryHours := 24
	if raw := os.Getenv("JWT_EXPIRY_HOURS"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("JWT_EXPIRY_HOURS must be a positive integer")
		}
		expiryHours = parsed
	}

	maxUploadMB := int64(10)
	if raw := os.Getenv("MAX_UPLOAD_MB"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("MAX_UPLOAD_MB must be a positive integer")
		}
		maxUploadMB = parsed
	}

	corsRaw := getEnvDefault("CORS_ORIGINS", "http://localhost:4200")
	var origins []string
	for _, o := range strings.Split(corsRaw, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return &Config{
		Port:                port,
		DBDSN:               dbDSN,
		JWTSecret:           jwtSecret,
		JWTExpiryHours:      expiryHours,
		UploadDir:           uploadDir,
		MaxUploadBytes:      maxUploadMB * 1024 * 1024,
		CORSOrigins:         origins,
		SeedSuperAdminEmail: getEnvDefault("SEED_SUPER_ADMIN_EMAIL", "superadmin@projectsphere.local"),
		SeedSuperAdminPass:  getEnvDefault("SEED_SUPER_ADMIN_PASSWORD", "SuperAdmin@123"),
		SeedSuperAdminName:  getEnvDefault("SEED_SUPER_ADMIN_NAME", "Platform Super Admin"),
		GinMode:             ginMode,
	}, nil
}

func getEnvDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
