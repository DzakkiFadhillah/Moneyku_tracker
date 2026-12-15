// Package store mendefinisikan akses data transaksi.
package store

import (
	"context"

	"github.com/username/keuangan/internal/transaction"
)

// Store adalah kontrak penyimpanan. Implementasi nyata ada di sqlite.go;
// tes API memakai implementasi in-memory.
type Store interface {
	List(ctx context.Context, f transaction.Filter) ([]transaction.Transaction, error)
	Create(ctx context.Context, t transaction.Transaction) (transaction.Transaction, error)
	// Update menimpa semua field. CreatedAt kosong = tanggal lama dipertahankan.
	// Mengembalikan transaction.ErrNotFound bila id tidak ada.
	Update(ctx context.Context, id int64, t transaction.Transaction) (transaction.Transaction, error)
	// Delete mengembalikan transaction.ErrNotFound bila id tidak ada.
	Delete(ctx context.Context, id int64) error
	Summary(ctx context.Context, f transaction.Filter) (transaction.Summary, error)
}
