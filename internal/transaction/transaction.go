// Package transaction berisi model data dan aturan validasi transaksi.
package transaction

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	TypeIncome  = "income"
	TypeExpense = "expense"

	dateLayout     = "2006-01-02"
	datetimeLayout = "2006-01-02 15:04:05"
)

// Transaction adalah satu baris pada tabel transactions.
type Transaction struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Amount    int64  `json:"amount"` // Rupiah, tanpa desimal
	Type      string `json:"type"`   // "income" | "expense"
	Category  string `json:"category"`
	CreatedAt string `json:"created_at"` // "YYYY-MM-DD HH:MM:SS"
}

// Input adalah body JSON untuk POST dan PUT.
type Input struct {
	Title    string `json:"title"`
	Amount   int64  `json:"amount"`
	Type     string `json:"type"`
	Category string `json:"category"`
	// Date opsional, format "YYYY-MM-DD". Kosong = hari ini (POST)
	// atau tidak diubah (PUT).
	Date string `json:"date"`
}

// Summary adalah ringkasan saldo.
type Summary struct {
	TotalIncome  int64 `json:"total_income"`
	TotalExpense int64 `json:"total_expense"`
	Balance      int64 `json:"balance"`
}

// Filter dipakai untuk daftar transaksi dan ringkasan.
// Nilai nol berarti "tidak difilter".
type Filter struct {
	Year     int // 0 = semua tahun
	Month    int // 1-12, 0 = semua bulan
	Category string
}

// ErrNotFound dikembalikan store saat ID tidak ada.
var ErrNotFound = errors.New("transaksi tidak ditemukan")

// ToTransaction memvalidasi input lalu mengubahnya menjadi Transaction.
// now dipakai sebagai tanggal bawaan dan sebagai jam pencatatan.
func (in Input) ToTransaction(now time.Time) (Transaction, error) {
	t := Transaction{
		Title:    strings.TrimSpace(in.Title),
		Amount:   in.Amount,
		Type:     strings.TrimSpace(in.Type),
		Category: strings.TrimSpace(in.Category),
	}

	switch {
	case t.Title == "":
		return t, errors.New("title wajib diisi")
	case utf8.RuneCountInString(t.Title) > 100:
		return t, errors.New("title maksimal 100 karakter")
	case t.Amount <= 0:
		return t, errors.New("amount harus lebih besar dari 0")
	case t.Type != TypeIncome && t.Type != TypeExpense:
		return t, fmt.Errorf("type harus %q atau %q", TypeIncome, TypeExpense)
	case t.Category == "":
		return t, errors.New("category wajib diisi")
	case utf8.RuneCountInString(t.Category) > 50:
		return t, errors.New("category maksimal 50 karakter")
	}

	if d := strings.TrimSpace(in.Date); d != "" {
		day, err := time.Parse(dateLayout, d)
		if err != nil {
			return t, errors.New("date harus berformat YYYY-MM-DD")
		}
		// Tanggal dari pengguna + jam saat dicatat, supaya urutan
		// transaksi di hari yang sama tetap masuk akal.
		t.CreatedAt = time.Date(day.Year(), day.Month(), day.Day(),
			now.Hour(), now.Minute(), now.Second(), 0, time.UTC).Format(datetimeLayout)
	}
	return t, nil
}

// DefaultCreatedAt mengisi CreatedAt dengan waktu sekarang bila masih kosong.
func (t *Transaction) DefaultCreatedAt(now time.Time) {
	if t.CreatedAt == "" {
		t.CreatedAt = now.Format(datetimeLayout)
	}
}
