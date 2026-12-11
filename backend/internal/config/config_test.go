package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestConfigLoad_Defaults(t *testing.T) {
	// Clear any env variables that might interfere
	os.Unsetenv("APP_ENV")
	os.Unsetenv("HTTP_PORT")
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("LOG_LEVEL")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected valid default config, got err: %v", err)
	}

	if cfg.HTTPPort != 8090 {
		t.Errorf("expected default HTTPPort 8090, got %d", cfg.HTTPPort)
	}

	if cfg.Environment != "development" {
		t.Errorf("expected default Environment 'development', got %s", cfg.Environment)
	}

	if cfg.LogLevel != "INFO" {
		t.Errorf("expected default LogLevel 'INFO', got %s", cfg.LogLevel)
	}

	if cfg.DBMaxOpenConns != 25 {
		t.Errorf("expected default DBMaxOpenConns 25, got %d", cfg.DBMaxOpenConns)
	}

	if cfg.DBConnMaxLifetime != 15*time.Minute {
		t.Errorf("expected default DBConnMaxLifetime 15m, got %v", cfg.DBConnMaxLifetime)
	}
}

func TestConfig_SecretMasking(t *testing.T) {
	cfg := &Config{
		DatabaseURL: "postgres://myuser:supersecretpassword@localhost:5432/mydb",
	}

	masked := cfg.MaskedDatabaseURL()
	if strings.Contains(masked, "supersecretpassword") {
		t.Errorf("MaskedDatabaseURL leaked secret password: %s", masked)
	}

	str := cfg.String()
	if strings.Contains(str, "supersecretpassword") {
		t.Errorf("String() leaked secret password: %s", str)
	}
}

func TestConfig_Validation(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(c *Config)
		wantErr bool
	}{
		{
			name: "invalid port 0",
			modify: func(c *Config) {
				c.HTTPPort = 0
			},
			wantErr: true,
		},
		{
			name: "invalid port 70000",
			modify: func(c *Config) {
				c.HTTPPort = 70000
			},
			wantErr: true,
		},
		{
			name: "empty database URL",
			modify: func(c *Config) {
				c.DatabaseURL = ""
			},
			wantErr: true,
		},
		{
			name: "invalid database URL scheme",
			modify: func(c *Config) {
				c.DatabaseURL = "http://localhost:5432"
			},
			wantErr: true,
		},
		{
			name: "idle conns exceeds max conns",
			modify: func(c *Config) {
				c.DBMaxOpenConns = 5
				c.DBMaxIdleConns = 10
			},
			wantErr: true,
		},
		{
			name: "invalid log level",
			modify: func(c *Config) {
				c.LogLevel = "TRACE_VERBOSE"
			},
			wantErr: true,
		},
		{
			name: "valid custom configuration",
			modify: func(c *Config) {
				c.HTTPPort = 9000
				c.LogLevel = "DEBUG"
				c.DBMaxOpenConns = 10
				c.DBMaxIdleConns = 5
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load()
			if err != nil {
				t.Fatalf("failed to load base config: %v", err)
			}
			tt.modify(cfg)
			err = cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}
