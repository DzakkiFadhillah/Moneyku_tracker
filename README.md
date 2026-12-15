 <div align="center">

# MONEYKU

**Personal Finance Tracker**

A simple personal finance application built with Go.

</div>

<p align="center">
  <img src="https://capsule-render.vercel.app/api?type=rect&color=0:0B1F3A,50:123D70,100:2563EB&height=240&section=header&text=MONEYKU&fontSize=65&fontColor=FFFFFF&fontAlignY=43&desc=PERSONAL%20FINANCE%20TRACKER&descSize=17&descColor=BFD8FF&descAlignY=65" width="100%" alt="Moneyku Banner"/>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.23+-2563EB?style=flat-square&logo=go&logoColor=white">
  <img src="https://img.shields.io/badge/SQLite-Database-2563EB?style=flat-square&logo=sqlite&logoColor=white">
  <img src="https://img.shields.io/badge/HTML-CSS-JavaScript-2563EB?style=flat-square">
</p>

---

## About

Moneyku is a simple web application designed to manage personal finances.

Track income, expenses, and balance through a clean interface with locally stored data.

Built with Go, SQLite, HTML, CSS, and vanilla JavaScript.

## Features

| Feature | Description |
|---|---|
| Transactions | Add, edit, and delete transactions |
| Balance | Automatically calculate your balance |
| Income | Track your total income |
| Expenses | Monitor your spending |
| Categories | Organize expenses by category |
| History | Filter transactions by month and category |
| Dark Mode | Light and dark themes |
| Responsive | Desktop and mobile support |

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend |
| SQLite | Database |
| HTML5 | Structure |
| CSS3 | Styling |
| JavaScript | Frontend interaction |
| go:embed | Embed frontend files |

## Getting Started

### Requirements

- Go 1.23+
- Internet connection for initial dependency installation.

### Installation

```bash
git clone https://github.com/USERNAME/NAMA-REPO.git
cd NAMA-REPO
```

Install dependencies:

```bash
go mod tidy
```

Run the application:

```bash
go run .
```

Open in your browser:

```text
http://localhost:8080
```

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

## API Reference

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/transactions` | Get transactions |
| POST | `/api/transactions` | Create transaction |
| PUT | `/api/transactions/{id}` | Update transaction |
| DELETE | `/api/transactions/{id}` | Delete transaction |
| GET | `/api/summary` | Get financial summary |

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `DB_PATH` | `keuangan.db` | SQLite database location |

## Testing

```bash
go vet ./...
go test ./...
```

## Roadmap

- [ ] Export reports to CSV/PDF
- [ ] Monthly budget management
- [ ] Monthly expense charts

## Data Storage

Moneyku stores financial data locally using SQLite.

Add the following to `.gitignore`:

```gitignore
*.db
*.db-journal
*.db-wal
*.db-shm
```

---

<p align="center">
  <sub>Built with Go · Moneyku</sub>
</p>
