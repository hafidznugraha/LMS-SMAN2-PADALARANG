package handler
import (
	"testing"
	"time"
)

func TestRentangSemester(t *testing.T) {
	tests := []struct {
		name        string
		tahunAjaran string
		semester    string
		wantOK      bool
		wantAwal    time.Time
		wantAkhir   time.Time
	}{
		// Positive Test
		{
			name:        "Positive - Semester ganjil valid",
			tahunAjaran: "2025/2026",
			semester:    "ganjil",
			wantOK:      true,
			wantAwal:    time.Date(2025, 7, 1, 0, 0, 0, 0, wib),
			wantAkhir:   time.Date(2026, 1, 1, 0, 0, 0, 0, wib),
		},
		{
			name:        "Positive - Semester genap valid",
			tahunAjaran: "2025/2026",
			semester:    "genap",
			wantOK:      true,
			wantAwal:    time.Date(2026, 1, 1, 0, 0, 0, 0, wib),
			wantAkhir:   time.Date(2026, 7, 1, 0, 0, 0, 0, wib),
		},
		// Edge Case
		{
			name:        "Edge - Spasi berlebih dan huruf kapital campuran",
			tahunAjaran: " 2025 / 2026 ",
			semester:    " GaNjIl ",
			wantOK:      true,
			wantAwal:    time.Date(2025, 7, 1, 0, 0, 0, 0, wib),
			wantAkhir:   time.Date(2026, 1, 1, 0, 0, 0, 0, wib),
		},
		// Negative Test
		{
			name:        "Negative - Format tahun ajaran tanpa slash",
			tahunAjaran: "2025-2026",
			semester:    "ganjil",
			wantOK:      false,
		},
		{
			name:        "Negative - Selisih tahun bukan 1",
			tahunAjaran: "2025/2027",
			semester:    "ganjil",
			wantOK:      false,
		},
		{
			name:        "Negative - Semester tidak dikenali",
			tahunAjaran: "2025/2026",
			semester:    "pendek",
			wantOK:      false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			awal, akhir, ok := rentangSemester(tc.tahunAjaran, tc.semester)
			if ok != tc.wantOK {
				t.Fatalf("expected ok=%v, got %v", tc.wantOK, ok)
			}
			if tc.wantOK {
				if !awal.Equal(tc.wantAwal) || !akhir.Equal(tc.wantAkhir) {
					t.Errorf("expected (%v, %v), got (%v, %v)", tc.wantAwal, tc.wantAkhir, awal, akhir)
				}
			}
		})
	}
}

func TestBulat1(t *testing.T) {
	tests := []struct {
		name  string
		input float64
		want  float64
	}{
		{"Positive - Pembulatan ke atas", 85.67, 85.7},
		{"Positive - Pembulatan ke bawah", 85.62, 85.6},
		{"Edge - Tepat setengah (.x5)", 85.55, 85.6},
		{"Edge - Nilai nol", 0.0, 0.0},
		{"Negative - Nilai negatif tetap dibulatkan", -12.34, -12.3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := bulat1(tc.input); got != tc.want {
				t.Errorf("bulat1(%v) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}