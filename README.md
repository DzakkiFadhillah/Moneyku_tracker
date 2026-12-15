# Moneyku

Moneyku adalah aplikasi pencatat pemasukan dan pengeluaran pribadi. Backend menggunakan Go (`net/http`) dan SQLite, sedangkan antarmuka memakai HTML, CSS, dan JavaScript murni. Folder `web/` di-embed langsung ke binary Go, jadi tidak ada build step frontend atau dependensi Node.js.

## Fitur

- Ringkasan saldo, total pemasukan, dan total pengeluaran.
- Catat dan edit transaksi dengan pilihan pemasukan/pengeluaran, kategori, nominal Rupiah, dan tanggal.
- Hapus transaksi dengan opsi urungkan selama beberapa detik sebelum penghapusan dikirim ke server.
- Filter riwayat berdasarkan bulan dan kategori.
- Ringkasan pengeluaran berdasarkan kategori.
- Pengelompokan riwayat berdasarkan hari.
- Tema terang dan gelap, mengikuti preferensi sistem pada penggunaan pertama.
- Layout responsif untuk desktop dan ponsel, termasuk dialog transaksi bergaya bottom sheet di layar kecil.
- Loading, empty, dan error state serta dukungan keyboard dan reduced motion.

## Menjalankan aplikasi

Butuh Go 1.23 atau lebih baru.

```bash
go mod tidy
go run .
```

Buka [http://localhost:8080](http://localhost:8080). Database `keuangan.db` dibuat otomatis di direktori kerja.

Konfigurasi melalui environment variable:

| Variabel | Default | Keterangan |
|---|---|---|
| `PORT` | `8080` | Port HTTP |
| `DB_PATH` | `keuangan.db` | Lokasi file SQLite |

Contoh PowerShell:

```powershell
$env:PORT = "8080"
$env:DB_PATH = "keuangan.db"
go run .
```

## API

Kontrak API dipertahankan agar kompatibel dengan versi sebelumnya.

| Method | Path | Keterangan |
|---|---|---|
| `GET` | `/api/transactions?month=12&year=2026&category=Makanan` | Daftar transaksi dengan filter opsional |
| `POST` | `/api/transactions` | Membuat transaksi |
| `PUT` | `/api/transactions/{id}` | Memperbarui transaksi |
| `DELETE` | `/api/transactions/{id}` | Menghapus transaksi, respons `204` |
| `GET` | `/api/summary?month=12&year=2026&category=Makanan` | Ringkasan pemasukan, pengeluaran, dan saldo |

Body `POST` dan `PUT`:

```json
{
  "title": "Makan siang",
  "amount": 25000,
  "type": "expense",
  "category": "Makanan",
  "date": "2026-12-15"
}
```

`amount` adalah integer Rupiah tanpa desimal. `date` opsional dan memakai format `YYYY-MM-DD`. Error API menggunakan format `{"error":"pesan"}`.

## Struktur project

```text
Moneyku/
├── main.go
├── go.mod
├── README.md
├── web/
│   ├── index.html
│   └── brand-mark.svg
└── internal/
    ├── api/
    │   ├── handler.go
    │   └── handler_test.go
    ├── store/
    │   ├── store.go
    │   └── sqlitestore/
    │       └── sqlite.go
    └── transaction/
        └── transaction.go
```

## Pengujian

```bash
go vet ./...
go test ./...
```

Tes handler mencakup alur tambah, daftar, filter, ringkasan, edit, hapus, dan validasi request.

## Catatan

Data disimpan lokal pada file SQLite yang ditentukan oleh `DB_PATH`. Jangan menghapus file database jika ingin mempertahankan riwayat transaksi.
