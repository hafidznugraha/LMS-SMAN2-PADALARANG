package handler

import (
	"testing"
	"time"
)

func TestStatusHadir(t *testing.T) {
	jamMasuk := defaultJamMasukMenit // 07:00 (420 menit)

	tests := []struct {
		name string
		now  time.Time
		want string
	}{
		{
			name: "Positive - Datang sebelum jam masuk (06:45)",
			now:  time.Date(2026, 12, 21, 6, 45, 0, 0, wib),
			want: "hadir",
		},
		{
			name: "Edge - Datang tepat jam masuk (07:00)",
			now:  time.Date(2026, 12, 21, 7, 0, 0, 0, wib),
			want: "hadir",
		},
		{
			name: "Negative - Datang lewat 1 menit (07:01)",
			now:  time.Date(2026, 12, 21, 7, 1, 0, 0, wib),
			want: "terlambat",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := statusHadir(tc.now, jamMasuk); got != tc.want {
				t.Errorf("statusHadir() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAlasanTidakBisaAbsen(t *testing.T) {
	jamPulang := defaultJamPulangMenit // 15:30

	tests := []struct {
		name     string
		now      time.Time
		adaKelas bool
		want     string
	}{
		{
			name:     "Positive - Hari sekolah, ada kelas, sebelum jam pulang",
			now:      time.Date(2026, 12, 21, 7, 15, 0, 0, wib), // Senin
			adaKelas: true,
			want:     "",
		},
		{
			name:     "Edge - Tepat jam pulang (15:30)",
			now:      time.Date(2026, 12, 21, 15, 30, 0, 0, wib),
			adaKelas: true,
			want:     "Presensi hari ini sudah ditutup",
		},
		{
			name:     "Negative - Siswa belum punya kelas",
			now:      time.Date(2026, 12, 21, 7, 0, 0, 0, wib),
			adaKelas: false,
			want:     "Kamu belum ditempatkan di kelas",
		},
		{
			name:     "Negative - Hari Sabtu (bukan hari sekolah)",
			now:      time.Date(2026, 12, 19, 7, 0, 0, 0, wib), // Sabtu
			adaKelas: true,
			want:     "Hari ini bukan hari sekolah",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := alasanTidakBisaAbsen(tc.now, jamPulang, tc.adaKelas); got != tc.want {
				t.Errorf("alasanTidakBisaAbsen() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseJamMenit(t *testing.T) {
	fallback := 420
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"Positive - Format jam valid 08:30", "08:30", 510},
		{"Edge - Batas maksimal 23:59", "23:59", 1439},
		{"Edge - Batas minimal 00:00", "00:00", 0},
		{"Negative - Jam di luar batas 25:00", "25:00", fallback},
		{"Negative - Format rusak", "abc", fallback},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseJamMenit(tc.input, fallback); got != tc.want {
				t.Errorf("parseJamMenit(%q) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}
}