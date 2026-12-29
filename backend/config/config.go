package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const (
	defaultDevJWTSecret  = "super-secret-jwt-key-lms-sman2"
	defaultDevJWTRefresh = "super-secret-jwt-refresh-key-lms-sman2"
)

type Config struct {
	Port                string
	DatabaseURL         string
	SupabaseURL         string
	SupabaseProjectRef  string
	SupabasePublishable string
	SupabaseSecretKey   string
	JWTSecret           string
	JWTRefresh          string
	AllowedOrigins      string
	Environment         string
	EnableAltcha        bool
}

func LoadConfig() *Config {
	envFiles := []string{".env", "backend/.env", "../.env"}
	loaded := false
	for _, file := range envFiles {
		if data, err := os.ReadFile(file); err == nil {
			if len(data) >= 3 && data[0] == 0xef && data[1] == 0xbb && data[2] == 0xbf {
				data = data[3:]
			}
			if envMap, err := godotenv.Unmarshal(string(data)); err == nil {
				for k, v := range envMap {
					if os.Getenv(k) == "" {
						_ = os.Setenv(k, v)
					}
				}
				loaded = true
				break
			}
		}
	}

	if !loaded {
		_ = godotenv.Load()
	}

	env := strings.ToLower(strings.TrimSpace(getEnv("APP_ENV", "development")))
	jwtSecretFallback := defaultDevJWTSecret
	jwtRefreshFallback := defaultDevJWTRefresh
	if env == "production" {
		jwtSecretFallback = ""
		jwtRefreshFallback = ""
	}

	cfg := &Config{
		Port:                getEnv("PORT", "8080"),
		DatabaseURL:         getEnv("DATABASE_URL", ""),
		SupabaseURL:         getEnv("SUPABASE_URL", ""),
		SupabaseProjectRef:  getEnv("SUPABASE_PROJECT_REF", ""),
		SupabasePublishable: getEnv("SUPABASE_PUBLISHABLE_KEY", ""),
		SupabaseSecretKey:   getEnv("SUPABASE_SECRET_KEY", ""),
		JWTSecret:           getEnv("JWT_SECRET", jwtSecretFallback),
		JWTRefresh:          getEnv("JWT_REFRESH_SECRET", jwtRefreshFallback),
		AllowedOrigins:      getEnv("ALLOWED_ORIGINS", "http://localhost:3000"),
		Environment:         env,
		EnableAltcha:        getEnv("ENABLE_ALTCHA", "false") == "true",
	}

	if cfg.DatabaseURL == "" && env != "production" {
		log.Println("[WARN] DATABASE_URL kosong! Pastikan file .env terbaca dengan benar.")
	}

	return cfg
}

// Validate memastikan variabel konfigurasi krusial terisi dengan aman saat mode production.
func (c *Config) Validate() error {
	if !strings.EqualFold(strings.TrimSpace(c.Environment), "production") {
		return nil
	}

	var problems []string
	if strings.TrimSpace(c.DatabaseURL) == "" {
		problems = append(problems, "DATABASE_URL wajib diisi")
	}
	if strings.TrimSpace(c.JWTSecret) == "" || c.JWTSecret == defaultDevJWTSecret || len(c.JWTSecret) < 32 {
		problems = append(problems, "JWT_SECRET wajib diisi minimal 32 karakter dan bukan nilai default")
	}
	if strings.TrimSpace(c.JWTRefresh) == "" || c.JWTRefresh == defaultDevJWTRefresh || len(c.JWTRefresh) < 32 {
		problems = append(problems, "JWT_REFRESH_SECRET wajib diisi minimal 32 karakter dan bukan nilai default")
	}
	origins := strings.TrimSpace(c.AllowedOrigins)
	if origins == "" || origins == "*" {
		problems = append(problems, "ALLOWED_ORIGINS wajib diisi domain produksi spesifik (bukan '*')")
	}
	if strings.TrimSpace(c.SupabaseURL) == "" {
		problems = append(problems, "SUPABASE_URL wajib diisi")
	}
	secretKey := strings.TrimSpace(c.SupabaseSecretKey)
	if secretKey == "" || strings.HasSuffix(secretKey, "...") {
		problems = append(problems, "SUPABASE_SECRET_KEY wajib diisi dengan secret key Supabase yang valid")
	}

	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
