package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/joho/godotenv"

	"github.com/hafidznugraha/lms-sman2-padalarang/backend/config"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/internal/model"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/internal/repository"
)

func TestWaliKelasRouteRBACWithoutDB(t *testing.T) {
	cfg := &config.Config{
		Port:           "8080",
		JWTSecret:      "test-secret-key-12345",
		AllowedOrigins: "http://localhost:3000",
	}

	app := SetupRouter(cfg)
	siswaToken := generateTestToken(uuid.New(), model.RoleSiswa, cfg.JWTSecret)
	guruToken := generateTestToken(uuid.New(), model.RoleGuru, cfg.JWTSecret)

	t.Run("Unauthenticated access to /wali-kelas/summary and /guru/kelas returns 401", func(t *testing.T) {
		for _, path := range []string{"/api/v1/wali-kelas/summary", "/api/v1/guru/kelas"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Gagal request %s: %v", path, err)
			}
			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("Expected 401 for %s, got %d", path, resp.StatusCode)
			}
		}
	})

	t.Run("Siswa cannot access wali-kelas or guru absensi endpoints", func(t *testing.T) {
		kelasID := uuid.New().String()
		paths := []string{
			"/api/v1/wali-kelas/summary",
			"/api/v1/guru/absensi?kelas_id=" + kelasID,
			"/api/v1/laporan/kelas/" + kelasID,
			"/api/v1/laporan/progres-nilai/" + kelasID,
			"/api/v1/absensi/kelas/" + kelasID,
		}
		for _, path := range paths {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Authorization", "Bearer "+siswaToken)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Gagal request %s: %v", path, err)
			}
			if resp.StatusCode != http.StatusForbidden {
				t.Errorf("Expected 403 for siswa on %s, got %d", path, resp.StatusCode)
			}
		}
	})

	t.Run("Guru cannot access kurikulum-only summary endpoints", func(t *testing.T) {
		for _, path := range []string{"/api/v1/laporan/summary", "/api/v1/absensi/rekap", "/api/v1/absensi/peringatan"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Authorization", "Bearer "+guruToken)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("Gagal request %s: %v", path, err)
			}
			if resp.StatusCode != http.StatusForbidden {
				t.Errorf("Expected 403 for guru on %s, got %d", path, resp.StatusCode)
			}
		}
	})
}

func TestWaliKelasAssignmentEnforcementWithDB(t *testing.T) {
	_ = godotenv.Load("../../.env")
	cfg := config.LoadConfig()
	if cfg.JWTSecret == "" {
		cfg.JWTSecret = "test-secret-key-12345"
	}

	db, _ := repository.InitDB(cfg)
	if db == nil {
		t.Skip("Database tidak tersedia, lewati tes integrasi wali kelas")
	}

	app := SetupRouter(cfg)

	userGuruBiasa := model.User{
		ID:           uuid.New(),
		Username:     "dion_guru_biasa_test",
		Email:        "dion_biasa@test.com",
		NamaLengkap:  "Dion Guru Biasa",
		Role:         model.RoleGuru,
		PasswordHash: "dummy",
	}
	db.Create(&userGuruBiasa)
	defer db.Delete(&userGuruBiasa)

	guruBiasa := model.Guru{
		ID:     uuid.New(),
		UserID: userGuruBiasa.ID,
		NIP:    "199001010001",
	}
	db.Create(&guruBiasa)
	defer db.Delete(&guruBiasa)

	userWaliA := model.User{
		ID:           uuid.New(),
		Username:     "wali_kelas_a_test",
		Email:        "wali_a@test.com",
		NamaLengkap:  "Wali Kelas A",
		Role:         model.RoleGuru,
		PasswordHash: "dummy",
	}
	db.Create(&userWaliA)
	defer db.Delete(&userWaliA)

	guruWaliA := model.Guru{
		ID:     uuid.New(),
		UserID: userWaliA.ID,
		NIP:    "199001010002",
	}
	db.Create(&guruWaliA)
	defer db.Delete(&guruWaliA)

	kelasA := model.Kelas{
		ID:         uuid.New(),
		NamaKelas:  "X-TEST-WALI-A",
		Tingkat:    10,
		Jurusan:    "IPA",
		WaliGuruID: &guruWaliA.ID,
	}
	db.Create(&kelasA)
	defer db.Delete(&kelasA)

	kelasB := model.Kelas{
		ID:        uuid.New(),
		NamaKelas: "X-TEST-WALI-B",
		Tingkat:   10,
		Jurusan:   "IPS",
	}
	db.Create(&kelasB)
	defer db.Delete(&kelasB)

	tokenGuruBiasa := generateTestToken(userGuruBiasa.ID, model.RoleGuru, cfg.JWTSecret)
	tokenWaliA := generateTestToken(userWaliA.ID, model.RoleGuru, cfg.JWTSecret)

	t.Run("Guru biasa tanpa kelas binaan ditolak 403 di seluruh endpoint wali kelas", func(t *testing.T) {
		getPaths := []string{
			"/api/v1/wali-kelas/summary",
			"/api/v1/laporan/kelas/" + kelasA.ID.String(),
			"/api/v1/laporan/progres-nilai/" + kelasA.ID.String(),
			"/api/v1/absensi/kelas/" + kelasA.ID.String(),
			"/api/v1/absensi/export-csv?kelas_id=" + kelasA.ID.String(),
			"/api/v1/guru/absensi?kelas_id=" + kelasA.ID.String(),
		}
		for _, p := range getPaths {
			req := httptest.NewRequest(http.MethodGet, p, nil)
			req.Header.Set("Authorization", "Bearer "+tokenGuruBiasa)
			resp, err := app.Test(req, 5000)
			if err != nil {
				t.Fatalf("Gagal request %s: %v", p, err)
			}
			if resp.StatusCode != http.StatusForbidden {
				t.Errorf("Guru biasa harus 403 di %s, didapat %d", p, resp.StatusCode)
			}
		}

		verifyPayload, _ := json.Marshal(map[string]string{
			"kelas_id": kelasA.ID.String(),
			"tanggal":  "2026-12-18",
		})
		reqVerify := httptest.NewRequest(http.MethodPost, "/api/v1/guru/absensi/verify", bytes.NewReader(verifyPayload))
		reqVerify.Header.Set("Authorization", "Bearer "+tokenGuruBiasa)
		reqVerify.Header.Set("Content-Type", "application/json")
		respVerify, err := app.Test(reqVerify, 5000)
		if err != nil {
			t.Fatalf("Gagal request verify: %v", err)
		}
		if respVerify.StatusCode != http.StatusForbidden {
			t.Errorf("Guru biasa harus 403 di /guru/absensi/verify, didapat %d", respVerify.StatusCode)
		}
	})

	t.Run("Wali Kelas A boleh akses kelas A tetapi ditolak 403 untuk kelas B", func(t *testing.T) {
		reqSummary := httptest.NewRequest(http.MethodGet, "/api/v1/wali-kelas/summary", nil)
		reqSummary.Header.Set("Authorization", "Bearer "+tokenWaliA)
		respSummary, err := app.Test(reqSummary, 5000)
		if err != nil {
			t.Fatalf("Gagal request summary: %v", err)
		}
		if respSummary.StatusCode != http.StatusOK {
			t.Errorf("Wali Kelas A harus 200 di /wali-kelas/summary, didapat %d", respSummary.StatusCode)
		}

		reqOwn := httptest.NewRequest(http.MethodGet, "/api/v1/laporan/progres-nilai/"+kelasA.ID.String(), nil)
		reqOwn.Header.Set("Authorization", "Bearer "+tokenWaliA)
		respOwn, err := app.Test(reqOwn, 5000)
		if err != nil {
			t.Fatalf("Gagal request progres kelas A: %v", err)
		}
		if respOwn.StatusCode != http.StatusOK {
			t.Errorf("Wali Kelas A harus 200 untuk kelasnya sendiri, didapat %d", respOwn.StatusCode)
		}

		reqOther := httptest.NewRequest(http.MethodGet, "/api/v1/laporan/progres-nilai/"+kelasB.ID.String(), nil)
		reqOther.Header.Set("Authorization", "Bearer "+tokenWaliA)
		respOther, err := app.Test(reqOther, 5000)
		if err != nil {
			t.Fatalf("Gagal request progres kelas B: %v", err)
		}
		if respOther.StatusCode != http.StatusForbidden {
			t.Errorf("Wali Kelas A harus 403 untuk kelas B, didapat %d", respOther.StatusCode)
		}
	})
}
