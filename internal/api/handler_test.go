package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"encoding/json"

	"github.com/username/keuangan/internal/transaction"
)

// memStore meniru perilaku SQLite untuk keperluan tes handler.
type memStore struct {
	nextID int64
	rows   []transaction.Transaction
}

func (m *memStore) match(t transaction.Transaction, f transaction.Filter) bool {
	d, _ := time.Parse("2006-01-02 15:04:05", t.CreatedAt)
	if f.Year != 0 && d.Year() != f.Year {
		return false
	}
	if f.Month != 0 && int(d.Month()) != f.Month {
		return false
	}
	return f.Category == "" || strings.EqualFold(t.Category, f.Category)
}

func (m *memStore) List(_ context.Context, f transaction.Filter) ([]transaction.Transaction, error) {
	out := []transaction.Transaction{}
	for _, t := range m.rows {
		if m.match(t, f) {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt > out[j].CreatedAt
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func (m *memStore) Create(_ context.Context, t transaction.Transaction) (transaction.Transaction, error) {
	m.nextID++
	t.ID = m.nextID
	m.rows = append(m.rows, t)
	return t, nil
}

func (m *memStore) Update(_ context.Context, id int64, t transaction.Transaction) (transaction.Transaction, error) {
	for i := range m.rows {
		if m.rows[i].ID == id {
			if t.CreatedAt == "" {
				t.CreatedAt = m.rows[i].CreatedAt
			}
			t.ID = id
			m.rows[i] = t
			return t, nil
		}
	}
	return t, transaction.ErrNotFound
}

func (m *memStore) Delete(_ context.Context, id int64) error {
	for i := range m.rows {
		if m.rows[i].ID == id {
			m.rows = append(m.rows[:i], m.rows[i+1:]...)
			return nil
		}
	}
	return transaction.ErrNotFound
}

func (m *memStore) Summary(ctx context.Context, f transaction.Filter) (transaction.Summary, error) {
	var s transaction.Summary
	rows, _ := m.List(ctx, f)
	for _, t := range rows {
		if t.Type == transaction.TypeIncome {
			s.TotalIncome += t.Amount
		} else {
			s.TotalExpense += t.Amount
		}
	}
	s.Balance = s.TotalIncome - s.TotalExpense
	return s, nil
}

func newTestServer() http.Handler {
	h := &Handler{store: &memStore{}, now: func() time.Time {
		return time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)
	}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/transactions", h.list)
	mux.HandleFunc("POST /api/transactions", h.create)
	mux.HandleFunc("PUT /api/transactions/{id}", h.update)
	mux.HandleFunc("DELETE /api/transactions/{id}", h.delete)
	mux.HandleFunc("GET /api/summary", h.summary)
	return mux
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAlurLengkap(t *testing.T) {
	h := newTestServer()

	// Tambah: gaji (Des), makan siang (Des, default hari ini), kopi (Nov).
	for _, body := range []string{
		`{"title":"Gaji","amount":5000000,"type":"income","category":"Gaji","date":"2026-12-01"}`,
		`{"title":"Makan Siang","amount":25000,"type":"expense","category":"Makanan"}`,
		`{"title":"Kopi Susu","amount":18000,"type":"expense","category":"Makanan","date":"2026-11-20"}`,
	} {
		if rec := do(t, h, "POST", "/api/transactions", body); rec.Code != http.StatusCreated {
			t.Fatalf("POST: status %d, body %s", rec.Code, rec.Body)
		}
	}

	// Daftar: terbaru dulu.
	var list []transaction.Transaction
	rec := do(t, h, "GET", "/api/transactions", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 || list[0].Title != "Makan Siang" || list[2].Title != "Kopi Susu" {
		t.Fatalf("urutan/jumlah salah: %+v", list)
	}
	if list[0].CreatedAt != "2026-12-15 10:30:00" {
		t.Errorf("tanggal bawaan salah: %s", list[0].CreatedAt)
	}

	// Filter bulan (tahun bawaan = 2026) dan kategori.
	rec = do(t, h, "GET", "/api/transactions?month=12", "")
	json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 2 {
		t.Errorf("filter month=12: dapat %d, mau 2", len(list))
	}
	rec = do(t, h, "GET", "/api/transactions?category=makanan", "")
	json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 2 {
		t.Errorf("filter category: dapat %d, mau 2", len(list))
	}

	// Ringkasan keseluruhan dan per bulan.
	var sum transaction.Summary
	rec = do(t, h, "GET", "/api/summary", "")
	json.Unmarshal(rec.Body.Bytes(), &sum)
	if sum.TotalIncome != 5000000 || sum.TotalExpense != 43000 || sum.Balance != 4957000 {
		t.Errorf("summary salah: %+v", sum)
	}
	rec = do(t, h, "GET", "/api/summary?month=11", "")
	json.Unmarshal(rec.Body.Bytes(), &sum)
	if sum.TotalExpense != 18000 || sum.Balance != -18000 {
		t.Errorf("summary November salah: %+v", sum)
	}

	// Edit: koreksi nominal; tanggal lama dipertahankan.
	rec = do(t, h, "PUT", "/api/transactions/2",
		`{"title":"Makan Siang","amount":30000,"type":"expense","category":"Makanan"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT: status %d, body %s", rec.Code, rec.Body)
	}
	var edited transaction.Transaction
	json.Unmarshal(rec.Body.Bytes(), &edited)
	if edited.Amount != 30000 || edited.CreatedAt != "2026-12-15 10:30:00" {
		t.Errorf("hasil edit salah: %+v", edited)
	}

	// Hapus, lalu hapus lagi -> 404.
	if rec := do(t, h, "DELETE", "/api/transactions/2", ""); rec.Code != http.StatusNoContent {
		t.Errorf("DELETE: status %d", rec.Code)
	}
	if rec := do(t, h, "DELETE", "/api/transactions/2", ""); rec.Code != http.StatusNotFound {
		t.Errorf("DELETE ulang: status %d, mau 404", rec.Code)
	}
}

func TestValidasiDanError(t *testing.T) {
	h := newTestServer()
	cases := []struct {
		name, method, path, body string
		want                     int
	}{
		{"judul kosong", "POST", "/api/transactions", `{"title":"  ","amount":1,"type":"income","category":"x"}`, 422},
		{"nominal nol", "POST", "/api/transactions", `{"title":"a","amount":0,"type":"income","category":"x"}`, 422},
		{"nominal negatif", "POST", "/api/transactions", `{"title":"a","amount":-5,"type":"income","category":"x"}`, 422},
		{"tipe salah", "POST", "/api/transactions", `{"title":"a","amount":1,"type":"transfer","category":"x"}`, 422},
		{"kategori kosong", "POST", "/api/transactions", `{"title":"a","amount":1,"type":"income","category":""}`, 422},
		{"tanggal salah", "POST", "/api/transactions", `{"title":"a","amount":1,"type":"income","category":"x","date":"15-12-2026"}`, 422},
		{"JSON rusak", "POST", "/api/transactions", `{bukan json`, 400},
		{"field asing", "POST", "/api/transactions", `{"title":"a","amount":1,"type":"income","category":"x","foo":1}`, 400},
		{"month salah", "GET", "/api/transactions?month=13", "", 400},
		{"month bukan angka", "GET", "/api/summary?month=abc", "", 400},
		{"id bukan angka", "DELETE", "/api/transactions/abc", "", 400},
		{"PUT id tidak ada", "PUT", "/api/transactions/99", `{"title":"a","amount":1,"type":"income","category":"x"}`, 404},
	}
	for _, c := range cases {
		if rec := do(t, h, c.method, c.path, c.body); rec.Code != c.want {
			t.Errorf("%s: status %d, mau %d (body %s)", c.name, rec.Code, c.want, rec.Body)
		}
	}
}

func TestDaftarKosongBerupaArray(t *testing.T) {
	rec := do(t, newTestServer(), "GET", "/api/transactions", "")
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("daftar kosong: %q, mau []", got)
	}
}
