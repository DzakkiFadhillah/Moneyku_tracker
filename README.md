<p align="center">
  <img src="https://capsule-render.vercel.app/api?type=slice&color=0:00ADD8,100:10b981&height=260&section=header&text=Moneyku&fontSize=80&fontColor=ffffff&animation=twinkling&fontAlignY=40&desc=Dibangun%20dengan%20Go&descSize=24&descAlignY=62" alt="Moneyku, dibangun dengan Go" width="100%">
</p>

<p align="center">
  <img src="https://readme-typing-svg.demolab.com?font=JetBrains+Mono&weight=600&size=22&pause=1000&color=10b981&center=true&vCenter=true&width=700&height=45&lines=$+go+mod+tidy;$+go+run+.;Moneyku+siap+di+localhost%3A8080;Catat+uang.+Pantau+saldo.+Tenang." alt="go run . lalu Moneyku siap di localhost:8080">
</p>

<p align="center">
  <img alt="Go 1.23+" src="https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white">
</p>

<p align="center">
  <img alt="SQLite" src="https://img.shields.io/badge/SQLite-pure%20Go-003B57?logo=sqlite&logoColor=white">
  <img alt="HTML5" src="https://img.shields.io/badge/HTML5-E34F26?logo=html5&logoColor=white">
  <img alt="CSS3" src="https://img.shields.io/badge/CSS3-1572B6">
  <img alt="JavaScript" src="https://img.shields.io/badge/JavaScript-vanilla-F7DF1E?logo=javascript&logoColor=black">
  <img alt="Tanpa build step" src="https://img.shields.io/badge/build%20step-none-10b981">
</p>

<p align="center">
  <a href="#tentang">Tentang</a> |
  <a href="#quick-start">Quick start</a> |
  <a href="#kenapa-go">Kenapa Go</a> |
  <a href="#tech-stack">Tech stack</a> |
  <a href="#fitur">Fitur</a> |
  <a href="#api">API</a> |
  <a href="#struktur-project">Struktur</a> |
  <a href="#pemecahan-masalah">Masalah umum</a>
</p>

---

## Tentang

**Moneyku** adalah aplikasi web untuk mencatat pemasukan dan pengeluaran pribadi. Tujuannya sederhana: mencatat satu transaksi harus cepat, dan kondisi keuanganmu bulan ini bisa terbaca sekilas.

Semuanya berjalan dari **satu binary Go**. Server, API, database, dan tampilan web ada dalam satu program. Tidak ada Node.js, tidak ada bundler, dan tidak ada server database terpisah. Datamu tersimpan di satu file SQLite di komputermu sendiri.

## Quick start

Sudah punya Go 1.23+? Tiga perintah cukup:

```bash
git clone https://github.com/USERNAME/NAMA-REPO.git && cd NAMA-REPO
go mod tidy
go run .
```

Buka **http://localhost:8080**. Belum punya Go, atau `go.exe` diblokir Windows? Lihat [Menjalankan aplikasi](#menjalankan-aplikasi) dan [Pemecahan masalah](#pemecahan-masalah).

## Kenapa Go

Seluruh backend Moneyku ditulis dengan **Go**, dan itu pilihan yang disengaja:

- **Satu binary, tanpa ribet.** `go build` menghasilkan satu file executable yang sudah berisi server, API, dan seluruh tampilan web (lewat `go:embed`). Memindahkannya cukup menyalin satu file.
- **Standard library sudah lengkap.** Routing, akses database, embed file, dan pengujian semuanya bawaan Go. Backend ini tidak memakai framework web.
- **Cepat dan hemat resource.** Cocok dijalankan di laptop biasa, server kecil, atau Codespaces.
- **Mudah dirawat.** Kodenya eksplisit dan kecil. Handler hanya bergantung pada interface `Store`, jadi database bisa diganti atau dipalsukan di tes tanpa mengubah logika API.

### Go di balik layar

| Paket Go | Dipakai untuk |
|---|---|
| `net/http` | Server dan routing dengan pola method + path (mis. `GET /api/transactions`, `DELETE /api/transactions/{id}`) |
| `embed` | Memasukkan folder `web/` ke dalam binary |
| `database/sql` | Akses SQLite lewat driver pure-Go |
| `encoding/json` | Membaca dan menulis body API |
| `context` | Membatalkan query database saat request dibatalkan |
| `os/signal` | Mematikan server dengan rapi saat menerima `Ctrl+C` |
| `testing` + `net/http/httptest` | Tes handler API tanpa menjalankan server sungguhan |

## Tech stack

| Lapisan | Teknologi | Peran |
|---|---|---|
| **Bahasa backend** | **Go 1.23+** | Server HTTP dan logika aplikasi |
| Routing | `net/http` (`ServeMux`) | Routing tanpa framework |
| Database | SQLite lewat [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) | Satu file `.db`. Driver pure-Go, jadi tidak butuh compiler C (CGO) |
| Frontend | HTML5, CSS3, JavaScript murni | Antarmuka tanpa framework. CSS memakai custom properties, `prefers-color-scheme`, dan `prefers-reduced-motion` |
| Pengemasan | `go:embed` | Folder `web/` dimasukkan ke dalam binary |
| Pengujian | `go test` dan `net/http/httptest` | Tes handler API dengan store in-memory |

## Fitur

**Pencatatan**
- Catat dan edit transaksi: judul, nominal Rupiah, tipe (pemasukan/pengeluaran), kategori, dan tanggal.
- Hapus transaksi dengan opsi **urungkan** selama beberapa detik. Penghapusan baru dikirim ke server setelah waktunya habis.

**Ringkasan dan analisis**
- Saldo, total pemasukan, dan total pengeluaran dihitung otomatis.
- Ringkasan pengeluaran per kategori.
- Filter riwayat berdasarkan bulan dan kategori.
- Riwayat dikelompokkan per hari, terbaru di atas.

**Pengalaman pengguna**
- Tema terang dan gelap, mengikuti preferensi sistem saat pertama dibuka.
- Layout responsif untuk desktop dan ponsel. Di layar kecil, form transaksi muncul sebagai *bottom sheet*.
- Ada state *loading*, *kosong*, dan *error* yang jelas.
- Bisa dipakai dengan keyboard, dan menghormati pengaturan *reduced motion*.

## Menjalankan aplikasi

### Prasyarat

- **Go 1.23 atau lebih baru.** Cek dengan `go version`. Unduh di [go.dev/dl](https://go.dev/dl/).
- Koneksi internet untuk langkah pertama (mengunduh driver SQLite).

### Langkah

```bash
git clone https://github.com/USERNAME/NAMA-REPO.git
cd NAMA-REPO

go mod tidy   # mengunduh dependensi (hanya perlu sekali)
go run .      # menjalankan server
```

Buka **http://localhost:8080**. File database `keuangan.db` dibuat otomatis di direktori kerja saat pertama dijalankan.

> Ganti `USERNAME/NAMA-REPO` dengan alamat repo-mu.

### Membuat satu file executable

```bash
go build -o moneyku .
./moneyku            # Windows: .\moneyku.exe
```

Semua tampilan web sudah ada di dalam file itu, jadi cukup salin satu file untuk memindahkannya.

### Menjalankan di GitHub Codespaces

1. Di halaman repo, klik **Code > Codespaces > Create codespace on main**.
2. Di terminal Codespace, jalankan `go mod tidy` lalu `go run .`.
3. Saat muncul notifikasi *port 8080 is available*, klik **Open in Browser**. Kalau notifikasinya hilang, buka tab **Ports** lalu klik ikon globe di baris 8080.

### Konfigurasi

Diatur lewat environment variable. Semuanya opsional.

| Variabel | Default | Keterangan |
|---|---|---|
| `PORT` | `8080` | Port HTTP |
| `DB_PATH` | `keuangan.db` | Lokasi file SQLite |

```bash
# macOS / Linux
PORT=3000 DB_PATH=data/moneyku.db go run .
```

```powershell
# Windows PowerShell
$env:PORT = "3000"
$env:DB_PATH = "moneyku.db"
go run .
```

## Cara kerjanya

```mermaid
flowchart LR
    B["Browser<br/>HTML, CSS, JS"] -->|"fetch /api/*"| H["net/http<br/>router + handler"]
    E["go:embed web/"] -->|"file statis"| B
    H --> V["Validasi input"]
    V --> S["Store<br/>(interface)"]
    S --> D[("SQLite<br/>keuangan.db")]
```

Handler API hanya bergantung pada interface `Store`, bukan langsung pada SQLite. Itu sebabnya tes handler bisa berjalan cepat memakai store in-memory.

## API

| Method | Path | Keterangan |
|---|---|---|
| `GET` | `/api/transactions` | Daftar transaksi (terbaru dulu), dengan filter opsional |
| `POST` | `/api/transactions` | Membuat transaksi. Respons `201` |
| `PUT` | `/api/transactions/{id}` | Memperbarui transaksi. Semua field dikirim ulang |
| `DELETE` | `/api/transactions/{id}` | Menghapus transaksi. Respons `204` |
| `GET` | `/api/summary` | Total pemasukan, total pengeluaran, dan saldo |

**Filter** untuk `GET /api/transactions` dan `GET /api/summary`:

| Parameter | Contoh | Keterangan |
|---|---|---|
| `month` | `12` | Bulan, 1 sampai 12 |
| `year` | `2026` | Tahun. Kalau `month` diisi tanpa `year`, tahun berjalan dipakai |
| `category` | `Makanan` | Kategori, tidak peka huruf besar/kecil |

**Body** untuk `POST` dan `PUT`:

```json
{
  "title": "Makan siang",
  "amount": 25000,
  "type": "expense",
  "category": "Makanan",
  "date": "2026-12-15"
}
```

| Field | Aturan |
|---|---|
| `title` | Wajib, maksimal 100 karakter |
| `amount` | Wajib, integer Rupiah lebih dari 0 (tanpa desimal) |
| `type` | `"income"` atau `"expense"` |
| `category` | Wajib, maksimal 50 karakter |
| `date` | Opsional, format `YYYY-MM-DD`. Kosong = hari ini saat `POST`, tidak berubah saat `PUT` |

**Contoh dengan curl:**

```bash
# Tambah transaksi
curl -X POST localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"title":"Makan siang","amount":25000,"type":"expense","category":"Makanan"}'

# Lihat transaksi Desember 2026 kategori Makanan
curl "localhost:8080/api/transactions?month=12&year=2026&category=Makanan"

# Ringkasan keseluruhan
curl localhost:8080/api/summary
# {"total_income":5000000,"total_expense":25000,"balance":4975000}
```

**Format error** selalu `{"error": "pesan"}`:

| Status | Arti |
|---|---|
| `400` | Request rusak: JSON tidak valid, field asing, `id` atau filter tidak valid |
| `404` | Transaksi dengan `id` itu tidak ada |
| `422` | Data tidak lolos validasi (mis. nominal 0, tipe salah) |
| `500` | Kesalahan di server |

## Struktur project

```text
Moneyku/
├── main.go                  # Titik masuk: buka database, pasang route, jalankan server
├── go.mod
├── README.md
├── .gitattributes           # Frontend tidak dihitung di statistik bahasa GitHub
├── web/                     # Frontend (di-embed ke binary)
│   ├── index.html
│   └── brand-mark.svg
└── internal/
    ├── api/                 # Handler HTTP dan tesnya
    │   ├── handler.go
    │   └── handler_test.go
    ├── store/               # Kontrak penyimpanan (interface Store)
    │   ├── store.go
    │   └── sqlitestore/     # Implementasi SQLite
    │       └── sqlite.go
    └── transaction/         # Model data dan aturan validasi
        └── transaction.go
```

## Pengujian

```bash
go vet ./...
go test ./...
```

Tes handler mencakup alur tambah, daftar, filter, ringkasan, edit, hapus, serta validasi request dan kode error.

## Pemecahan masalah

| Gejala | Penyebab dan solusi |
|---|---|
| `no required module provides package modernc.org/sqlite` | Dependensi belum diunduh. Jalankan `go mod tidy`. |
| `go.exe` diblokir (*Application Control policy has blocked this file*) | Windows memblokir program Go, biasanya karena Smart App Control atau S mode. Pilihan paling aman tanpa mengubah pengaturan keamanan: jalankan lewat [GitHub Codespaces](#menjalankan-di-github-codespaces). |
| `bind: address already in use` | Port 8080 sedang dipakai. Jalankan di port lain, mis. `PORT=3000 go run .`. |
| Data hilang setelah pindah folder | `DB_PATH` bersifat relatif terhadap direktori tempat kamu menjalankan program. Jalankan dari folder yang sama atau pakai path absolut. |
| Halaman kosong atau tidak ter-update setelah mengubah `web/` | File web di-embed saat kompilasi. Hentikan server (`Ctrl+C`) lalu jalankan `go run .` lagi. |

## Rencana pengembangan

- [ ] Ekspor laporan bulanan ke CSV/PDF
- [ ] Batas anggaran per kategori dengan peringatan saat terlampaui
- [ ] Grafik tren pengeluaran antarbulan

## Catatan data

Data disimpan lokal di file SQLite yang ditentukan oleh `DB_PATH`. Jangan menghapus file itu kalau ingin mempertahankan riwayat transaksi, dan buat cadangan secara berkala dengan menyalinnya.

File database berisi data keuangan pribadi, jadi **jangan di-commit ke Git**. Tambahkan ke `.gitignore`:

```gitignore
*.db
*.db-journal
*.db-wal
*.db-shm
```

<p align="center">
  <img src="https://capsule-render.vercel.app/api?type=slice&color=0:00ADD8,100:10b981&height=120&section=footer" alt="" width="100%">
</p>
