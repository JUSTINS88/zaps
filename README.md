# zaps

A fast, minimal URL shortener built with Go and PostgreSQL — usable from both your terminal (CLI) and a lightweight web UI.

**Live demo:** [zaps.my.id](https://zaps.my.id)

---

## Table of Contents

- [About](#about)
- [Features](#features)
- [Tech Stack](#tech-stack)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [Configuration](#configuration)
- [API Reference](#api-reference)
- [Security](#security)
- [Benchmark](#benchmark)
- [Contributing](#contributing)
- [Roadmap](#roadmap)
- [License](#license)
- [Author](#author)

---

## About

`zaps` was built for developers who spend most of their time in the terminal and want a quick way to shorten links, generate QR codes, and track clicks without switching context. It works anonymously out of the box, with optional accounts for managing link history and personal CLI API keys.

---

## Features

- **Custom & Random Slugs** — Create readable aliases or auto-generated 7-character slugs.
- **Destination Preview & Click Stats** — Preview target URLs before redirecting and check click counts on `/stats`.
- **Terminal CLI** — Shorten links directly from your shell, display QR codes in the terminal, or export them as PNG.
- **User Accounts & Dashboard** — Optional sign-up/login with personal link history (sortable by date or clicks) and one-click CLI API key generation.
- **Web QR & Share** — Instant QR code with the `zaps` mark, PNG download, and native Web Share support.

---

## Tech Stack

- **Language & HTTP:** Go (`net/http`, `html/template`, `go:embed`)
- **Database:** PostgreSQL, `sqlc`, `goose`
- **Authentication:** JWT, `HttpOnly` refresh token cookies, Argon2id, SHA-256
- **CLI:** `pflag`, `skip2/go-qrcode`

---

## Architecture

```mermaid
flowchart LR
    CLI["zaps CLI (X-API-Key)"] --> API["zapsd HTTP Server"]
    Web["Embedded Web UI (JWT + Cookie)"] --> API
    API --> Cache["In-Memory Cache (sync.RWMutex)"]
    API --> DB["PostgreSQL (sqlc)"]
```

- **Backend (`cmd/zapsd`)** serves both the JSON API and the embedded HTML frontend from a single binary.
- **Hot slug lookups** are served from a thread-safe in-memory cache (`sync.RWMutex`), while click updates run asynchronously against PostgreSQL.
- **Auth middleware** supports both `X-API-Key` (for CLI) and `Authorization: Bearer <jwt>` (for web), with automatic token refresh via `POST /refresh`.

---

## Project Structure

```text
.
├── cmd/
│   ├── zaps/           # CLI client (shorten, login, register, config, QR)
│   └── zapsd/          # HTTP server, routes, and handlers
├── db/
│   ├── migrations/     # SQL schema migrations (goose)
│   └── queries/        # SQL queries for sqlc
├── internal/
│   ├── analytics/      # User link history service
│   ├── auth/           # Registration, login, JWT, refresh tokens, API keys
│   ├── link/           # Link creation, cache, resolution, and click tracking
│   ├── server/
│   │   └── middleware/ # Auth middleware (X-API-Key & Bearer JWT)
│   ├── store/          # Generated sqlc database code
│   └── web/            # Embedded HTML pages and SVG assets
├── .env.example
├── docker-compose.yml  # Local PostgreSQL (Docker) setup
└── sqlc.yaml
```

---

## Getting Started

### Prerequisites

- Go 1.24+
- PostgreSQL — **or** Docker & Docker Compose (recommended for local development)
- `goose` (for running migrations)

### Install CLI

```bash
go install github.com/JUSTINS88/zaps/cmd/zaps@latest
```

### Run Server Locally

1. Clone the repository:
   ```bash
   git clone https://github.com/JUSTINS88/zaps.git
   cd zaps
   ```
2. Start PostgreSQL using Docker (skip this if you already have a local PostgreSQL instance):
   ```bash
   docker compose up -d
   ```
   This starts a PostgreSQL 17 container (`zapsDB`) on port `5432` with database `zaps` and credentials `postgres` / `postgres`. Data is persisted in `./database/postgres-data` (gitignored).
3. Create your `.env` file from `.env.example`:
   ```bash
   cp .env.example .env
   ```
   Set `DB_URL` and generate a `JWT_SECRET_KEY`:
   ```bash
   openssl rand -hex 32
   ```
   ```env
   DB_URL=postgres://postgres:postgres@localhost:5432/zaps?sslmode=disable
   PORT=8080
   JWT_SECRET_KEY=<generated-secret>
   ```
4. Run database migrations:
   ```bash
   goose -dir db/migrations postgres "postgres://postgres:postgres@localhost:5432/zaps?sslmode=disable" up
   ```
5. Start the server:
   ```bash
   go run ./cmd/zapsd
   ```

To stop the database container later:
```bash
docker compose down
```

### CLI Usage

```bash
# Optional: authenticate your CLI (saves api_key to ~/.zaps.json)
zaps register
zaps login
# Or set an API key generated from /dashboard:
zaps config --apikey zaps_your_api_key

# Shorten links (works both authenticated and anonymously)
zaps https://example.com -s my-slug
zaps https://example.com -q        # print QR code in terminal
zaps https://example.com -q -S     # print QR code and save <slug>.png
```

---

## Configuration

### Server (`.env`)

| Variable | Description |
| --- | --- |
| `DB_URL` | PostgreSQL connection string |
| `PORT` | HTTP server port (default: `8080`) |
| `JWT_SECRET_KEY` | Secret key for signing JWT access tokens |

### CLI (Environment / `~/.zaps.json`)

| Variable | Description |
| --- | --- |
| `ZAPS_API_URL` | Override server base URL (default: `https://zaps.my.id`) |
| `ZAPS_API_KEY` | Override API key from `~/.zaps.json` |

---

## API Reference

| Method | Endpoint | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/links` | Optional (`Bearer` / `X-API-Key`) | Create a short link |
| `GET` | `/api/links/{slug}/stats` | Optional (`Bearer` / `X-API-Key`) | Get click count and link metadata |
| `GET` | `/api/links/count` | Public | Get total shortened links count |
| `GET` | `/{slug}` | Public | Render destination preview page and track clicks |
| `POST` | `/register` | Public | Create a user account |
| `POST` | `/login` | Public | Sign in and receive `access_token` + `Login-Session` cookie |
| `POST` | `/refresh` | Cookie (`Login-Session`) | Refresh expired `access_token` |
| `POST` | `/api/key` | Required (`Bearer`) | Generate or regenerate CLI API key |
| `GET` | `/dashboard/history` | Required (`Bearer`) | List user's links (`?clicks=1` to sort by clicks) |

---

## Security

- Passwords are hashed using **Argon2id**.
- CLI API keys are stored as **SHA-256 hashes** — plaintext keys are shown only once upon generation.
- Refresh tokens are stored in **`HttpOnly`, `Secure`, `SameSite=Lax`** cookies and validated against the database (`revoked_at IS NULL` and `expires_at > NOW()`).
- Private link stats return `404 Slug not found` to unauthorized viewers to prevent slug enumeration.

---

## Benchmark

Tested locally on **Linux (amd64), Intel Core i7-13620H, Go 1.27.3, local PostgreSQL** with the in-memory `sync.RWMutex` cache using [`hey`](https://github.com/rakyll/hey):

```bash
hey -n 1000 -c 50 -disable-redirects http://localhost:8080/<slug>
```

| Metric | Without Cache (DB-only) | With Cache (`sync.RWMutex`) |
| --- | --- | --- |
| Throughput | ~1,593 req/s | **~11,125 req/s** (~7×) |
| Median Latency (p50) | 7.4 ms | **1.8 ms** |
| p95 Latency | 225.5 ms | **14.8 ms** |
| Status | 1000/1000 (`200 OK`, 0 errors) | 1000/1000 (`200 OK`, 0 errors) |

---

## Contributing

Contributions are welcome!

1. Fork the repository and create a feature branch (`git checkout -b feat/your-feature`).
2. Keep changes focused and run `go test ./...` before committing.
3. Open a Pull Request describing what you changed and why.

---

## Roadmap

- [ ] Migrate web frontend to React
- [ ] Per-IP rate limiting on write/auth endpoints
- [ ] CLI `zaps history`, `zaps stats`, & auto-copy (`-c`)
- [ ] Edit & delete links from dashboard and CLI
- [ ] Link expiration time & max click limits
- [ ] Password-protected links
- [ ] Virus & malware URL checker
- [ ] Region-based click analytics
- [ ] Change password & account management
- [ ] Docker multi-stage build & GitHub Actions CI/CD

---

## License

This project is licensed under the MIT License — see [LICENSE](LICENSE) for details.

---

## Author

**Justin Sepvian**
- Website & Blog: [justinsep.me](https://justinsep.me)
- GitHub: [@JUSTINS88](https://github.com/JUSTINS88)
