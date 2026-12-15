 <p align="center">
  <img src="https://capsule-render.vercel.app/api?type=rect&color=0:003B57,45:007D9C,100:00ADD8&height=230&section=header&text=MONEYKU&fontSize=76&fontColor=FFFFFF&fontAlignY=43&desc=PERSONAL%20FINANCE%20TRACKER&descSize=17&descColor=D9F5FC&descAlignY=65" width="100%" alt="Moneyku"/>
</p>

<p align="center">
  A personal finance tracker built with Go.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.23-00ADD8?style=flat-square&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/SQLite-003B57?style=flat-square&logo=sqlite&logoColor=white" />
  <img src="https://img.shields.io/badge/Vanilla%20JS-F7DF1E?style=flat-square&logo=javascript&logoColor=black" />
</p>

---

## Overview

Moneyku is a lightweight web application for managing personal finances.

It provides a straightforward way to record transactions, monitor income and expenses, and keep track of your current balance.

The application runs on a single Go server, with SQLite handling local data storage and a frontend built without additional JavaScript frameworks.

## Features

- Record income and expenses.
- Edit and delete transactions.
- Automatic balance calculation.
- Monthly financial summaries.
- Expense breakdown by category.
- Filter transaction history.
- Light and dark themes.
- Responsive interface.
- Local SQLite storage.

## Technology

| Layer | Technology |
|---|---|
| Backend | Go 1.23+ |
| HTTP Server | net/http |
| Database | SQLite |
| Database Driver | modernc.org/sqlite |
| Frontend | HTML5, CSS3, JavaScript |
| Asset Embedding | go:embed |
| Testing | Go testing, httptest |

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

## Getting Started

**Requirements**

- Go 1.23 or later.
- Internet connection for initial dependency installation.

**Clone the repository**

```bash
git clone https://github.com/USERNAME/NAMA-REPO.git
cd NAMA-REPO
```

**Install dependencies**

```bash
go mod tidy
```

**Run the application**

```bash
go run .
```

Open `http://localhost:8080` in your browser.

The SQLite database file is created automatically when the application starts.

## Configuration

Moneyku supports environment-based configuration.

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `DB_PATH` | `keuangan.db` | SQLite database path |

Example:

```powershell
$env:PORT = "3000"
$env:DB_PATH = "moneyku.db"
go run .
```

## API Reference

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/transactions` | Retrieve transactions |
| POST | `/api/transactions` | Create a transaction |
| PUT | `/api/transactions/{id}` | Update a transaction |
| DELETE | `/api/transactions/{id}` | Delete a transaction |
| GET | `/api/summary` | Retrieve financial summary |

Transaction endpoints support filtering by month, year, and category.

## Testing

Run static analysis:

```bash
go vet ./...
```

Run tests:

```bash
go test ./...
```

## Build

Compile the application into a standalone executable:

```bash
go build -o moneyku .
```

On Windows:

```powershell
go build -o moneyku.exe .
```

## Roadmap

- [ ] Export financial reports.
- [ ] Monthly budget limits.
- [ ] Monthly expense trends.

## Data

Transactions are stored locally in SQLite.

Keep the database file out of version control by adding:

```gitignore
*.db
*.db-journal
*.db-wal
*.db-shm
```

---

<p align="center">
  <sub>Moneyku · Built with Go</sub>
</p>
