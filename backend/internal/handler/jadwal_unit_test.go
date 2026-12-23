package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestCreateJadwalValidation(t *testing.T) {
	app := fiber.New()
	h := NewJadwalHandler()
	app.Post("/jadwal", h.CreateJadwal)

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "Negative - Payload JSON tidak valid",
			body:       `{invalid-json`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "Negative - ID kelas bukan UUID valid",
			body:       `{"kelas_id":"bukan-uuid","mapel_id":"11111111-1111-1111-1111-111111111111","hari":"Senin","jam_mulai":"08:00","jam_selesai":"09:30"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "Negative - Hari kosong",
			body:       `{"kelas_id":"11111111-1111-1111-1111-111111111111","mapel_id":"22222222-2222-2222-2222-222222222222","hari":"   ","jam_mulai":"08:00","jam_selesai":"09:30"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "Edge - Jam mulai tepat sama dengan jam selesai",
			body:       `{"kelas_id":"11111111-1111-1111-1111-111111111111","mapel_id":"22222222-2222-2222-2222-222222222222","hari":"Senin","jam_mulai":"08:00","jam_selesai":"08:00"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "Negative - Jam mulai lebih akhir dari jam selesai",
			body:       `{"kelas_id":"11111111-1111-1111-1111-111111111111","mapel_id":"22222222-2222-2222-2222-222222222222","hari":"Senin","jam_mulai":"10:00","jam_selesai":"08:00"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "Positive (lolos validasi) - Berhenti di DB unavailable karena unit test terisolasi",
			body:       `{"kelas_id":"11111111-1111-1111-1111-111111111111","mapel_id":"22222222-2222-2222-2222-222222222222","hari":"Senin","jam_mulai":"08:00","jam_selesai":"09:30"}`,
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/jadwal", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test error: %v", err)
			}
			if resp.StatusCode != tc.wantStatus {
				t.Errorf("expected status %d, got %d", tc.wantStatus, resp.StatusCode)
			}
		})
	}
}