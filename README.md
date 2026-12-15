# Moneyku

Aplikasi pencatatan keuangan pribadi berbasis Go untuk membantu mengelola pemasukan, pengeluaran, dan saldo dalam satu tempat.

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat-square&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/SQLite-Database-003B57?style=flat-square&logo=sqlite&logoColor=white" />
  <img src="https://img.shields.io/badge/Frontend-Vanilla-10B981?style=flat-square" />
</p>

---

## Tentang

Moneyku adalah aplikasi web sederhana untuk mencatat dan memantau kondisi keuangan pribadi.

Dibangun menggunakan Go sebagai backend, SQLite sebagai database, serta HTML, CSS, dan JavaScript untuk frontend.

Seluruh aplikasi berjalan dalam satu program tanpa membutuhkan Node.js, bundler, maupun database server terpisah.

## Fitur

- Pencatatan pemasukan dan pengeluaran.
- Edit dan hapus transaksi.
- Ringkasan saldo secara otomatis.
- Rekap pemasukan dan pengeluaran.
- Statistik pengeluaran berdasarkan kategori.
- Filter transaksi berdasarkan bulan dan kategori.
- Tema terang dan gelap.
- Tampilan responsif untuk desktop dan mobile.
- Penyimpanan data menggunakan SQLite.

## Tech Stack

| Teknologi | Penggunaan |
|---|---|
| Go | Backend dan HTTP server |
| SQLite | Database |
| HTML5 | Struktur halaman |
| CSS3 | Styling dan layout |
| JavaScript | Interaksi frontend |
| go:embed | Embedding file frontend |

## Preview

<p align="center">
  <i>Moneyku — Personal Finance Tracker</i>
</p>

<!-- Tambahkan screenshot aplikasi di sini -->

## Quick Start

### Requirements

- Go 1.23 atau lebih baru.
- Koneksi internet untuk mengunduh dependensi pertama kali.

### Installation

```bash
git clone https://github.com/USERNAME/NAMA-REPO.git
cd NAMA-REPO
```

Install dependencies:

```bash
go mod tidy
```

Jalankan aplikasi:

```bash
go run .
```

Buka browser:

```text
http://localhost:8080
```

Database `keuangan.db` akan dibuat secara otomatis.

## Project Structure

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

## API

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/transactions` | Mengambil transaksi |
| POST | `/api/transactions` | Menambahkan transaksi |
| PUT | `/api/transactions/{id}` | Mengubah transaksi |
| DELETE | `/api/transactions/{id}` | Menghapus transaksi |
| GET | `/api/summary` | Mengambil ringkasan keuangan |

## Configuration

Moneyku mendukung konfigurasi melalui environment variable.

| Variable | Default | Description |
|---|---|---|
| PORT | 8080 | HTTP server port |
| DB_PATH | keuangan.db | Lokasi database |

## Testing

Jalankan pemeriksaan kode:

```bash
go vet ./...
```

Jalankan unit test:

```bash
go test ./...
```

## Development Plan

- [ ] Export laporan keuangan ke CSV/PDF.
- [ ] Pengaturan batas anggaran.
- [ ] Grafik pengeluaran bulanan.

## Data Storage

Seluruh data transaksi disimpan secara lokal menggunakan SQLite.

Pastikan file database tidak ikut diunggah ke repository publik.

Tambahkan konfigurasi berikut ke `.gitignore`:

```gitignore
*.db
*.db-journal
*.db-wal
*.db-shm
```

---

<p align="center">
  Built with Go.
</p>
