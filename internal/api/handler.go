// Package api berisi handler HTTP untuk endpoint /api/*.
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/username/keuangan/internal/store"
	"github.com/username/keuangan/internal/transaction"
)

type Handler struct {
	store store.Store
	now   func() time.Time
}

// New membuat router untuk semua endpoint API.
func New(s store.Store) http.Handler {
	h := &Handler{store: s, now: time.Now}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/transactions", h.list)
	mux.HandleFunc("POST /api/transactions", h.create)
	mux.HandleFunc("PUT /api/transactions/{id}", h.update)
	mux.HandleFunc("DELETE /api/transactions/{id}", h.delete)
	mux.HandleFunc("GET /api/summary", h.summary)
	return mux
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	f, err := h.filter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	items, err := h.store.List(r.Context(), f)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	t, ok := h.decode(w, r)
	if !ok {
		return
	}
	t.DefaultCreatedAt(h.now())
	created, err := h.store.Create(r.Context(), t)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	t, ok := h.decode(w, r)
	if !ok {
		return
	}
	updated, err := h.store.Update(r.Context(), id, t)
	if errors.Is(err, transaction.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := h.store.Delete(r.Context(), id)
	if errors.Is(err, transaction.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	f, err := h.filter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sum, err := h.store.Summary(r.Context(), f)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

// filter membaca ?month=12&year=2026&category=Makanan.
// Bila month diberikan tanpa year, tahun berjalan dipakai.
func (h *Handler) filter(r *http.Request) (transaction.Filter, error) {
	q := r.URL.Query()
	f := transaction.Filter{Category: strings.TrimSpace(q.Get("category"))}

	if v := q.Get("month"); v != "" {
		m, err := strconv.Atoi(v)
		if err != nil || m < 1 || m > 12 {
			return f, errors.New("month harus angka 1-12")
		}
		f.Month = m
		f.Year = h.now().Year()
	}
	if v := q.Get("year"); v != "" {
		y, err := strconv.Atoi(v)
		if err != nil || y < 1970 || y > 9999 {
			return f, errors.New("year tidak valid")
		}
		f.Year = y
	}
	return f, nil
}

// decode membaca dan memvalidasi body JSON. Bila gagal, respons error sudah ditulis.
func (h *Handler) decode(w http.ResponseWriter, r *http.Request) (transaction.Transaction, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var in transaction.Input
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "body JSON tidak valid: "+err.Error())
		return transaction.Transaction{}, false
	}
	t, err := in.ToTransaction(h.now())
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return t, false
	}
	return t, true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "id tidak valid")
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("gagal menulis respons: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("error internal: %v", err)
	writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
}
