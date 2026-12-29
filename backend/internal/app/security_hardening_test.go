package app_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/config"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/internal/app"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/internal/model"
)

func TestPreviouslyPublicRoutesRequireAuth(t *testing.T) {
	cfg := &config.Config{
		Port:           "8080",
		AllowedOrigins: "https://lms.sman2padalarang.sch.id",
		JWTSecret:      "test-secret-key-at-least-32-chars-long",
		JWTRefresh:     "test-refresh-key-at-least-32-chars-long",
		Environment:    "production",
	}
	fiberApp := app.SetupRouter(cfg)

	sampleID := uuid.New().String()
	cases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/materi", ""},
		{http.MethodGet, "/api/v1/materi/" + sampleID + "/download", ""},
		{http.MethodGet, "/api/v1/tugas/" + sampleID + "/komentar", ""},
		{http.MethodPost, "/api/v1/tugas/" + sampleID + "/komentar", `{"pesan":"halo"}`},
		{http.MethodDelete, "/api/v1/tugas/" + sampleID + "/komentar/" + sampleID, ""},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path+" tanpa token harus 401", func(t *testing.T) {
			var bodyReader *bytes.Buffer
			if tc.body != "" {
				bodyReader = bytes.NewBufferString(tc.body)
			} else {
				bodyReader = &bytes.Buffer{}
			}
			req := httptest.NewRequest(tc.method, tc.path, bodyReader)
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			resp, err := fiberApp.Test(req)
			if err != nil {
				t.Fatalf("gagal request: %v", err)
			}
			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("expected 401 Unauthorized, got %d", resp.StatusCode)
			}
		})
	}

	signToken := func(role model.UserRole) string {
		claims := jwt.MapClaims{
			"user_id":  uuid.New().String(),
			"username": "user_test",
			"role":     string(role),
			"exp":      time.Now().Add(15 * time.Minute).Unix(),
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		s, err := tok.SignedString([]byte(cfg.JWTSecret))
		if err != nil {
			t.Fatalf("gagal sign token: %v", err)
		}
		return s
	}

	t.Run("GET /api/v1/materi dengan role siswa harus 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/materi", nil)
		req.Header.Set("Authorization", "Bearer "+signToken(model.RoleSiswa))
		resp, err := fiberApp.Test(req)
		if err != nil {
			t.Fatalf("gagal request: %v", err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 Forbidden, got %d", resp.StatusCode)
		}
	})

	t.Run("POST komentar hanya dengan cookie lms_access_token tetap 401 (anti-CSRF)", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/tugas/"+sampleID+"/komentar", bytes.NewBufferString(`{"pesan":"test"}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "lms_access_token", Value: signToken(model.RoleSiswa)})
		resp, err := fiberApp.Test(req)
		if err != nil {
			t.Fatalf("gagal request: %v", err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401 Unauthorized for cookie-only POST, got %d", resp.StatusCode)
		}
	})

	t.Run("Logout di mode production harus menyertakan flag Secure pada cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
		resp, err := fiberApp.Test(req)
		if err != nil {
			t.Fatalf("gagal request: %v", err)
		}
		setCookie := resp.Header.Get("Set-Cookie")
		if !strings.Contains(strings.ToLower(setCookie), "secure") {
			t.Errorf("expected Secure flag on Set-Cookie in production, got: %s", setCookie)
		}
	})
}
