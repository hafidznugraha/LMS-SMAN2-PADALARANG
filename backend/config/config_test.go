package config

import (
	"strings"
	"testing"
)

func TestConfigValidate(t *testing.T) {
	t.Run("development mode skips strict production validation", func(t *testing.T) {
		cfg := &Config{
			Environment: "development",
		}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected nil error in development, got: %v", err)
		}
	})

	t.Run("production rejects missing and default values", func(t *testing.T) {
		cfg := &Config{
			Environment:    "production",
			JWTSecret:      defaultDevJWTSecret,
			JWTRefresh:     "short",
			AllowedOrigins: "*",
		}
		err := cfg.Validate()
		if err == nil {
			t.Fatal("expected validation error in production, got nil")
		}
		msg := err.Error()
		for _, expected := range []string{"DATABASE_URL", "JWT_SECRET", "JWT_REFRESH_SECRET", "ALLOWED_ORIGINS", "SUPABASE_URL", "SUPABASE_SECRET_KEY"} {
			if !strings.Contains(msg, expected) {
				t.Errorf("expected error message to mention %s, got: %s", expected, msg)
			}
		}
	})

	t.Run("production accepts valid complete configuration", func(t *testing.T) {
		cfg := &Config{
			Environment:       "production",
			DatabaseURL:       "postgresql://user:pass@db.example.com:6543/postgres?sslmode=require",
			JWTSecret:         "prod-access-secret-key-at-least-32-bytes-long",
			JWTRefresh:        "prod-refresh-secret-key-at-least-32-bytes-long",
			AllowedOrigins:    "https://lms.sman2padalarang.sch.id",
			SupabaseURL:       "https://example.supabase.co",
			SupabaseSecretKey: "sb_secret_valid_production_key_123456",
		}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected valid production config to pass, got: %v", err)
		}
	})
}
