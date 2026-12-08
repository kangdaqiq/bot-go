package services

import (
	"strings"
	"testing"
)

func TestGenerateContactInfoIncludesAddress(t *testing.T) {
	students := []Siswa{
		{
			Nama:      "Budi Santoso",
			NIS:       "0012345678",
			NamaKelas: "X-RPL-1",
			TglLahir:  "2010-05-15",
			Alamat:    "Jl. Merdeka No. 10, Bandung",
			NoWa:      "6281234567890",
			WaOrtu:    "6289876543210",
		},
		{
			Nama:      "Siti Aminah",
			NIS:       "0087654321",
			NamaKelas: "X-RPL-2",
			TglLahir:  "",
			Alamat:    "   ",
			NoWa:      "",
			WaOrtu:    "",
		},
	}

	msg := GenerateContactInfo(students, "Budi")

	if !strings.Contains(msg, "📍 Alamat: Jl. Merdeka No. 10, Bandung") {
		t.Errorf("Expected address to be included in output, got:\n%s", msg)
	}
	if !strings.Contains(msg, "📍 Alamat: -") {
		t.Errorf("Expected empty/whitespace address to render as '-', got:\n%s", msg)
	}
}
