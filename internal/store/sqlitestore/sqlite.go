package sqlitestore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "modernc.org/sqlite" // driver SQLite pure-Go, tanpa CGO

	"github.com/username/keuangan/internal/transaction"
)

const schema = `
CREATE TABLE IF NOT EXISTS transactions (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	title      TEXT    NOT NULL,
	amount     INTEGER NOT NULL CHECK (amount > 0),
	type       TEXT    NOT NULL CHECK (type IN ('income', 'expense')),
	category   TEXT    NOT NULL,
	created_at DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions (created_at);
`

const columns = "id, title, amount, type, category, created_at"

// SQLite menyimpan transaksi di satu file .db.
type SQLite struct {
	db *sql.DB
}

// OpenSQLite membuka (atau membuat) database di path dan menjalankan migrasi.
func OpenSQLite(path string) (*SQLite, error) {
	dsn := path + "?_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite hanya mengizinkan satu penulis; satu koneksi menghindari "database is locked".
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrasi gagal: %w", err)
	}
	return &SQLite{db: db}, nil
}

func (s *SQLite) Close() error { return s.db.Close() }

// where menyusun klausa WHERE dari filter. created_at disimpan sebagai
// "YYYY-MM-DD HH:MM:SS" sehingga strftime bisa dipakai langsung.
func where(f transaction.Filter) (string, []any) {
	var conds []string
	var args []any
	if f.Year != 0 {
		conds = append(conds, "strftime('%Y', created_at) = ?")
		args = append(args, fmt.Sprintf("%04d", f.Year))
	}
	if f.Month != 0 {
		conds = append(conds, "strftime('%m', created_at) = ?")
		args = append(args, fmt.Sprintf("%02d", f.Month))
	}
	if f.Category != "" {
		conds = append(conds, "category = ? COLLATE NOCASE")
		args = append(args, f.Category)
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func (s *SQLite) List(ctx context.Context, f transaction.Filter) ([]transaction.Transaction, error) {
	w, args := where(f)
	rows, err := s.db.QueryContext(ctx,
		"SELECT "+columns+" FROM transactions"+w+" ORDER BY created_at DESC, id DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []transaction.Transaction{} // bukan nil, agar JSON menjadi [] bukan null
	for rows.Next() {
		var t transaction.Transaction
		if err := rows.Scan(&t.ID, &t.Title, &t.Amount, &t.Type, &t.Category, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *SQLite) get(ctx context.Context, id int64) (transaction.Transaction, error) {
	var t transaction.Transaction
	err := s.db.QueryRowContext(ctx,
		"SELECT "+columns+" FROM transactions WHERE id = ?", id,
	).Scan(&t.ID, &t.Title, &t.Amount, &t.Type, &t.Category, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return t, transaction.ErrNotFound
	}
	return t, err
}

func (s *SQLite) Create(ctx context.Context, t transaction.Transaction) (transaction.Transaction, error) {
	res, err := s.db.ExecContext(ctx,
		"INSERT INTO transactions (title, amount, type, category, created_at) VALUES (?, ?, ?, ?, ?)",
		t.Title, t.Amount, t.Type, t.Category, t.CreatedAt)
	if err != nil {
		return t, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return t, err
	}
	return s.get(ctx, id)
}

func (s *SQLite) Update(ctx context.Context, id int64, t transaction.Transaction) (transaction.Transaction, error) {
	res, err := s.db.ExecContext(ctx,
		`UPDATE transactions
		 SET title = ?, amount = ?, type = ?, category = ?,
		     created_at = COALESCE(NULLIF(?, ''), created_at)
		 WHERE id = ?`,
		t.Title, t.Amount, t.Type, t.Category, t.CreatedAt, id)
	if err != nil {
		return t, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return t, transaction.ErrNotFound
	}
	return s.get(ctx, id)
}

func (s *SQLite) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM transactions WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return transaction.ErrNotFound
	}
	return nil
}

func (s *SQLite) Summary(ctx context.Context, f transaction.Filter) (transaction.Summary, error) {
	w, args := where(f)
	var sum transaction.Summary
	err := s.db.QueryRowContext(ctx,
		`SELECT
			COALESCE(SUM(CASE WHEN type = 'income'  THEN amount END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount END), 0)
		 FROM transactions`+w, args...,
	).Scan(&sum.TotalIncome, &sum.TotalExpense)
	sum.Balance = sum.TotalIncome - sum.TotalExpense
	return sum, err
}
