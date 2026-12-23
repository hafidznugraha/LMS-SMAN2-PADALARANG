package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestNotifikasiService_KirimKeKelas(t *testing.T) {
	svc := GetNotifikasiService()
	validKelasID := uuid.New()

	tests := []struct {
		name      string
		db        *gorm.DB
		kelasID   uuid.UUID
		wantCount int
		wantErr   bool
	}{
		{
			name:      "Negative - DB nil (simulasi koneksi gagal)",
			db:        nil,
			kelasID:   validKelasID,
			wantCount: 0,
			wantErr:   true,
		},
		{
			name:      "Negative - kelasID Nil",
			db:        &gorm.DB{}, // Stub struct DB kosong
			kelasID:   uuid.Nil,
			wantCount: 0,
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svc.KirimKeKelas(tc.db, tc.kelasID, "Judul", "Pesan", "tugas", "/siswa/tugas")
			if (err != nil) != tc.wantErr {
				t.Fatalf("expected err=%v, got %v", tc.wantErr, err)
			}
			if got != tc.wantCount {
				t.Errorf("expected count=%d, got %d", tc.wantCount, got)
			}
		})
	}
}

func TestNotifikasiService_KirimBatch(t *testing.T) {
	svc := GetNotifikasiService()

	t.Run("Edge - Daftar userID kosong", func(t *testing.T) {
		count, err := svc.KirimBatch(&gorm.DB{}, []uuid.UUID{}, "Judul", "Pesan", "info", "/")
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if count != 0 {
			t.Errorf("expected 0, got %d", count)
		}
	})

	t.Run("Negative - DB nil", func(t *testing.T) {
		count, err := svc.KirimBatch(nil, []uuid.UUID{uuid.New()}, "Judul", "Pesan", "info", "/")
		if err != nil || count != 0 {
			t.Errorf("expected (0, nil) when db is nil, got (%d, %v)", count, err)
		}
	})
}

func TestNotifikasiService_FormatDeadlineIndo(t *testing.T) {
	svc := GetNotifikasiService()
	wib := time.FixedZone("WIB", 7*3600)

	tests := []struct {
		name string
		t    time.Time
		want string
	}{
		{
			name: "Positive - Bulan Desember",
			t:    time.Date(2026, 12, 21, 14, 5, 0, 0, wib),
			want: "21 Desember 2026, 14:05 WIB",
		},
		{
			name: "Edge - Awal tahun (1 Januari 00:00)",
			t:    time.Date(2026, 1, 1, 0, 0, 0, 0, wib),
			want: "01 Januari 2026, 00:00 WIB",
		},
		{
			name: "Edge - Akhir bulan Februari",
			t:    time.Date(2026, 2, 28, 23, 59, 0, 0, wib),
			want: "28 Februari 2026, 23:59 WIB",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := svc.FormatDeadlineIndo(tc.t); got != tc.want {
				t.Errorf("FormatDeadlineIndo() = %q, want %q", got, tc.want)
			}
		})
	}
}