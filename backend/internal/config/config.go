package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all configuration for the AgentVault backend control plane.
type Config struct {
	Environment           string
	HTTPPort              int
	DatabaseURL           string
	DBMaxOpenConns        int
	DBMaxIdleConns        int
	DBConnMaxLifetime     time.Duration
	DBConnMaxIdleTime     time.Duration
	LogLevel              string
	RequestTimeout        time.Duration
	SecretTokensToMask    []string
	JWTSecret             string
	SandboxNamespace      string
	DefaultTimeoutSeconds int
	MaxTimeoutSeconds     int
	MaxTaskOutputBytes    int
	SeedOperatorEmail     string
	SeedOperatorPassword  string
	SeedViewerEmail       string
	SeedViewerPassword    string
}

// Load loads configuration from environment variables with safe local defaults.
func Load() (*Config, error) {
	cfg := &Config{
		Environment:           getEnv("APP_ENV", "development"),
		HTTPPort:              getEnvInt("HTTP_PORT", 8090),
		DatabaseURL:           getEnv("DATABASE_URL", "postgres://agentvault:agentvault_dev_password@localhost:5432/agentvault?sslmode=disable"),
		DBMaxOpenConns:        getEnvInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:        getEnvInt("DB_MAX_IDLE_CONNS", 5),
		DBConnMaxLifetime:     getEnvDuration("DB_CONN_MAX_LIFETIME", 15*time.Minute),
		DBConnMaxIdleTime:     getEnvDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute),
		LogLevel:              strings.ToUpper(getEnv("LOG_LEVEL", "INFO")),
		RequestTimeout:        getEnvDuration("REQUEST_TIMEOUT", 30*time.Second),
		SecretTokensToMask:    parseSecretTokens(getEnv("SECRET_TOKENS", "")),
		JWTSecret:             getEnv("JWT_SECRET", "agentvault-local-dev-jwt-secret-change-in-prod"),
		SandboxNamespace:      getEnv("SANDBOX_NAMESPACE", "agentvault-sandbox"),
		DefaultTimeoutSeconds: getEnvInt("DEFAULT_TIMEOUT_SECONDS", 30),
		MaxTimeoutSeconds:     getEnvInt("MAX_TIMEOUT_SECONDS", 60),
		MaxTaskOutputBytes:    getEnvInt("MAX_TASK_OUTPUT_BYTES", 65536),
		SeedOperatorEmail:     getEnv("SEED_OPERATOR_EMAIL", "operator@agentvault.local"),
		SeedOperatorPassword:  getEnv("SEED_OPERATOR_PASSWORD", "operator-dev-pass"),
		SeedViewerEmail:       getEnv("SEED_VIEWER_EMAIL", "viewer@agentvault.local"),
		SeedViewerPassword:    getEnv("SEED_VIEWER_PASSWORD", "viewer-dev-pass"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// Validate validates that mandatory configuration values are sound.
func (c *Config) Validate() error {
	if c.HTTPPort < 1 || c.HTTPPort > 65535 {
		return fmt.Errorf("HTTP_PORT must be between 1 and 65535, got %d", c.HTTPPort)
	}

	if strings.TrimSpace(c.DatabaseURL) == "" {
		return fmt.Errorf("DATABASE_URL cannot be empty")
	}

	// Validate DB URL format
	parsedURL, err := url.Parse(c.DatabaseURL)
	if err != nil || parsedURL.Scheme != "postgres" && parsedURL.Scheme != "postgresql" {
		return fmt.Errorf("DATABASE_URL must be a valid postgres URI (got scheme %q)", parsedURL.Scheme)
	}

	if c.DBMaxOpenConns <= 0 {
		return fmt.Errorf("DB_MAX_OPEN_CONNS must be greater than 0")
	}

	if c.DBMaxIdleConns < 0 {
		return fmt.Errorf("DB_MAX_IDLE_CONNS cannot be negative")
	}

	if c.DBMaxIdleConns > c.DBMaxOpenConns {
		return fmt.Errorf("DB_MAX_IDLE_CONNS (%d) cannot exceed DB_MAX_OPEN_CONNS (%d)", c.DBMaxIdleConns, c.DBMaxOpenConns)
	}

	validLogLevels := map[string]bool{
		"DEBUG": true,
		"INFO":  true,
		"WARN":  true,
		"ERROR": true,
	}
	if !validLogLevels[c.LogLevel] {
		return fmt.Errorf("invalid LOG_LEVEL %q; must be one of DEBUG, INFO, WARN, ERROR", c.LogLevel)
	}

	if strings.TrimSpace(c.JWTSecret) == "" {
		return fmt.Errorf("JWT_SECRET cannot be empty")
	}

	if strings.TrimSpace(c.SandboxNamespace) == "" {
		return fmt.Errorf("SANDBOX_NAMESPACE cannot be empty")
	}

	if c.DefaultTimeoutSeconds <= 0 || c.MaxTimeoutSeconds <= 0 || c.DefaultTimeoutSeconds > c.MaxTimeoutSeconds {
		return fmt.Errorf("invalid timeout bounds: DEFAULT_TIMEOUT_SECONDS (%d) and MAX_TIMEOUT_SECONDS (%d)", c.DefaultTimeoutSeconds, c.MaxTimeoutSeconds)
	}

	return nil
}

// MaskedDatabaseURL returns the database URL with password safely redacted.
func (c *Config) MaskedDatabaseURL() string {
	parsed, err := url.Parse(c.DatabaseURL)
	if err != nil {
		return "[REDACTED_INVALID_DB_URL]"
	}
	return parsed.Redacted()
}

// String returns a representation of the config safe for logging (secrets redacted).
func (c *Config) String() string {
	return fmt.Sprintf(
		"Environment=%s HTTPPort=%d DatabaseURL=%s DBMaxOpen=%d DBMaxIdle=%d LogLevel=%s",
		c.Environment,
		c.HTTPPort,
		c.MaskedDatabaseURL(),
		c.DBMaxOpenConns,
		c.DBMaxIdleConns,
		c.LogLevel,
	)
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultVal
	}
	return val
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultVal
	}
	val, err := time.ParseDuration(valStr)
	if err != nil {
		return defaultVal
	}
	return val
}

func parseSecretTokens(input string) []string {
	if input == "" {
		return nil
	}
	parts := strings.Split(input, ",")
	var result []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
