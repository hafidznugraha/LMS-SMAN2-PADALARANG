package handler

import "testing"

func TestIsFileExtensionAllowed_Modul7(t *testing.T) {
	tests := []struct {
		name       string
		filename   string
		formatSpec string
		wantOK     bool
	}{
		// Positive Test
		{"Positive - PDF diizinkan", "jawaban.pdf", "pdf, docx", true},
		{"Positive - DOCX masuk ke spec word", "makalah.docx", "word", true},
		// Edge Case
		{"Edge - Ekstensi huruf kapital (.PDF)", "TUGAS_AKHIR.PDF", "pdf", true},
		{"Edge - Format spec 'all' menerima semua", "presentasi.pptx", "all", true},
		{"Edge - Format spec kosong menerima semua", "catatan.txt", "", true},
		// Negative Test
		{"Negative - Ekstensi tidak sesuai format guru", "foto.jpg", "pdf, docx", false},
		{"Negative - File tanpa ekstensi", "README", "pdf", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ok, msg := isFileExtensionAllowed(tc.filename, tc.formatSpec)
			if ok != tc.wantOK {
				t.Errorf("isFileExtensionAllowed(%q, %q) = (%v, %q), want %v",
					tc.filename, tc.formatSpec, ok, msg, tc.wantOK)
			}
			if !tc.wantOK && msg == "" {
				t.Errorf("expected error message when file is disallowed")
			}
		})
	}
}