# Moneyku

<p align="center">
  <img src="https://capsule-render.vercel.app/api?type=rect&color=0:003B57,50:007D9C,100:00ADD8&height=180&section=header&text=MONEYKU&fontSize=48&fontColor=FFFFFF&fontAlignY=42&desc=PERSONAL%20FINANCE%20TRACKER&descSize=14&descAlignY=65&descColor=EAFBFF" width="100%" />
</p>

<p align="center">
  A simple personal finance tracker built with Go and modern web technologies.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/HTML5-E34F26?style=flat-square&logo=html5&logoColor=white" />
  <img src="https://img.shields.io/badge/CSS3-1572B6?style=flat-square&logo=css3&logoColor=white" />
  <img src="https://img.shields.io/badge/JavaScript-F7DF1E?style=flat-square&logo=javascript&logoColor=black" />
  <img src="https://img.shields.io/badge/SQLite-003B57?style=flat-square&logo=sqlite&logoColor=white" />
</p>

## Overview

Moneyku is a lightweight personal finance application designed to help users manage and track their daily income and expenses.

The application uses Go for its backend, SQLite for local data storage, and a native web frontend built with HTML, CSS, and vanilla JavaScript.

## Features

- Add, edit, and delete transactions
- Undo deleted transactions
- View balance, income, and expense summaries
- Category-based expense breakdown
- Filter transactions by month and category
- View daily transaction history
- Light and dark mode
- Responsive interface
- Loading, empty, and error states
- Keyboard accessibility and reduced-motion support

## Tech Stack

| Technology | Purpose |
|---|---|
| Go 1.23+ | Backend application |
| HTML5 | Frontend structure |
| CSS3 | Styling and responsive layout |
| JavaScript | Frontend interactions |
| SQLite | Local database |
| `net/http` | HTTP server and API |
| `go:embed` | Embedding frontend assets |

The frontend uses vanilla JavaScript without a frontend framework or bundler. SQLite runs locally through `modernc.org/sqlite`, so no separate database server is required.

## Project Structure

```text
moneyku/
├── main.go
├── go.mod
├── README.md
├── .gitattributes
│
├── internal/
│   ├── api/
│   │   ├── handler.go
│   │   └── handler_test.go
│   │
│   ├── store/
│   │   ├── store.go
│   │   └── sqlitestore/
│   │       └── sqlite.go
│   │
│   └── transaction/
│       └── transaction.go
│
└── web/
    ├── index.html
    └── brand-mark.svg
```

## Getting Started

### Requirements

- Go 1.23 or newer

### Clone the repository

```bash
git clone <repository-url>
cd moneyku
```

### Run the application

```bash
go run .
```

Open the application in your browser:

```text
http://localhost:8080
```

## Configuration

Moneyku supports the following environment variables:

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Application server port |
| `DB_PATH` | `keuangan.db` | SQLite database location |

Example:

```bash
PORT=8080 DB_PATH=keuangan.db go run .
```

## API Reference

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/transactions` | Retrieve transactions |
| POST | `/api/transactions` | Create a transaction |
| PUT | `/api/transactions/{id}` | Update a transaction |
| DELETE | `/api/transactions/{id}` | Delete a transaction |
| GET | `/api/summary` | Retrieve financial summary |

## Testing

Run the test suite:

```bash
go test ./...
```

Check code quality:

```bash
go vet ./...
```

## Build

Build Moneyku into a standalone executable:

```bash
go build -o moneyku .
```

The frontend assets are embedded into the Go binary using `go:embed`.

## Roadmap

- [ ] Export transactions to CSV and PDF
- [ ] Category-based budgets
- [ ] Monthly financial trends

## Data Storage

Moneyku stores transaction data locally using SQLite. The database file is created based on the configured `DB_PATH`.

Database files and their SQLite journal files should not be committed to the repository.

---

<p align="center">
  Built with Go, HTML, CSS, JavaScript, and SQLite.
</p>
