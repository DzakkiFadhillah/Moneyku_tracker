package transaction

import (
	"testing"
	"time"
)

func TestInputToTransaction(t *testing.T) {
	now := time.Date(2026, time.December, 15, 10, 30, 45, 0, time.UTC)

	t.Run("valid input with selected date", func(t *testing.T) {
		input := Input{Title: "  Makan siang  ", Amount: 25000, Type: TypeExpense, Category: " Makanan ", Date: "2026-12-10"}
		got, err := input.ToTransaction(now)
		if err != nil {
			t.Fatalf("ToTransaction() error = %v", err)
		}
		if got.Title != "Makan siang" || got.Category != "Makanan" {
			t.Fatalf("input tidak di-trim: %+v", got)
		}
		if got.CreatedAt != "2026-12-10 10:30:45" {
			t.Fatalf("CreatedAt = %q", got.CreatedAt)
		}
	})

	t.Run("date kosong memakai waktu sekarang saat default diisi", func(t *testing.T) {
		got, err := (Input{Title: "Gaji", Amount: 5000000, Type: TypeIncome, Category: "Gaji"}).ToTransaction(now)
		if err != nil {
			t.Fatalf("ToTransaction() error = %v", err)
		}
		if got.CreatedAt != "" {
			t.Fatalf("CreatedAt sebelum default harus kosong, dapat %q", got.CreatedAt)
		}
		got.DefaultCreatedAt(now)
		if got.CreatedAt != "2026-12-15 10:30:45" {
			t.Fatalf("DefaultCreatedAt() = %q", got.CreatedAt)
		}
	})
}

func TestInputValidation(t *testing.T) {
	base := Input{Title: "Transaksi", Amount: 1000, Type: TypeExpense, Category: "Lainnya"}
	cases := []struct {
		name string
		edit func(*Input)
	}{
		{"judul kosong", func(v *Input) { v.Title = " " }},
		{"judul terlalu panjang", func(v *Input) { v.Title = string(make([]byte, 101)) }},
		{"nominal nol", func(v *Input) { v.Amount = 0 }},
		{"nominal negatif", func(v *Input) { v.Amount = -1 }},
		{"tipe tidak dikenal", func(v *Input) { v.Type = "transfer" }},
		{"kategori kosong", func(v *Input) { v.Category = " " }},
		{"kategori terlalu panjang", func(v *Input) { v.Category = string(make([]byte, 51)) }},
		{"tanggal salah", func(v *Input) { v.Date = "15-12-2026" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := base
			tc.edit(&input)
			if _, err := input.ToTransaction(time.Now()); err == nil {
				t.Fatal("ToTransaction() seharusnya menolak input")
			}
		})
	}
}
