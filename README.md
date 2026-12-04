# zaps

A minimal URL shortener built with Go, PostgreSQL, and `sqlc` — usable from both the terminal (CLI) and a lightweight embedded web UI.

Live demo: [zaps.my.id](https://zaps.my.id)

## Features
- Shorten URLs with custom or auto-generated 6-character slugs
- Destination preview page before leaving `zaps.my.id` so visitors can inspect the target URL
- Public link stats page (`/stats`) to view total clicks and link metadata
- Optional user accounts (`/register`, `/login`, `/dashboard`) with JWT + refresh tokens
- Personal link history in `/dashboard` (`GET /dashboard/history`) with sorting by newest or most clicks
- Personal CLI API key (`POST /api/key`, `X-API-Key` header) stored hashed in PostgreSQL, with one-click regeneration
- Web QR code generator with centered `zaps` mark, PNG download, and native Web Share support
- Terminal CLI (`zaps`) with `register`, `login`, `config --apikey`, terminal QR code (`-q`), and PNG export (`-S`)
- URL (`http`/`https` only) and slug validation to prevent invalid redirects and reserved-path conflicts

## Tech Stack
- **Backend:** Go (`net/http`, `html/template`, `go:embed` single-binary web UI)
- **Auth:** JWT access tokens, refresh tokens, Argon2/bcrypt password hashing, SHA-256 hashed API keys
- **Database:** PostgreSQL, `sqlc`, `goose` migrations, bounded connection pooling
- **Performance:** Thread-safe in-memory lookup cache (`sync.RWMutex`) & async click tracking
- **CLI:** `pflag`, `skip2/go-qrcode`

## Install CLI
```bash
go install github.com/JUSTINS88/zaps/cmd/zaps@latest
```

## Project Structure
- `cmd/zapsd` — HTTP server (`POST /api/links`, `POST /api/key`, `POST /register`, `POST /login`, `POST /refresh`, `GET /dashboard/history`, `GET /api/links/{slug}/stats`, `GET /api/links/count`, `GET /{slug}`)
- `cmd/zaps` — CLI client
- `internal/auth` — User registration, login, JWT, refresh tokens, and API key hashing
- `internal/analytics` — User link history queries sorted by creation date or click count
- `internal/server/middleware` — `OptionalAuth` & `IsAuthenticated` supporting both `Authorization: Bearer <jwt>` and `X-API-Key`
- `internal/web` — Embedded frontend (`index.html`, `stats.html`, `preview.html`, `login.html`, `register.html`, `dashboard.html`, `zaps-mark.svg`)
- `internal/store` — `sqlc` generated database layer
- `db/` — SQL migrations (`goose`) and queries

## Running Locally
1. Start PostgreSQL and run migrations in `db/migrations/`.
2. Copy `.env.example` to `.env` and set `DB_URL` and `JWT_SECRET`.
3. Run the server:
   ```bash
   go run ./cmd/zapsd
   ```
4. Use the CLI:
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

## API
- `POST /register` — Create a user account (`{"email", "password"}`)
- `POST /login` — Authenticate and receive `access_token` + `Login-Session` cookie
- `POST /refresh` — Exchange `Login-Session` refresh token cookie for a new `access_token`
- `POST /api/key` — Generate or regenerate your CLI API key (requires `Authorization: Bearer <jwt>`)
- `GET /dashboard/history` — Get authenticated user's shortened link history (optional `?clicks=1` to sort by clicks)
- `POST /api/links` — Create a short link (optional `Authorization: Bearer <jwt>` or `X-API-Key: <api_key>`)
  ```json
  {
    "original_link": "https://example.com",
    "slug": "optional-slug"
  }
  ```
- `GET /api/links/{slug}/stats` — Get click count and link metadata (`404` if not found)
- `GET /api/links/count` — Get total number of shortened links
- `GET /{slug}` — Render destination preview page and track clicks

## Benchmark (Local)

Tested locally against PostgreSQL on the direct `302 Found` redirect handler using [`hey`](https://github.com/rakyll/hey):

```bash
hey -n 1000 -c 50 -disable-redirects http://localhost:8080/<slug>
```

| Metric | Before Cache (DB) | After Cache (`sync.RWMutex`) |
| --- | --- | --- |
| Throughput | ~2,210 req/s | **~9,110 req/s** |
| Median Latency (p50) | 2.0 ms | **1.3 ms** |
| p95 Latency | 78.0 ms | **22.1 ms** |
| Status | 1000/1000 (`302 Found`, 0 errors) | 1000/1000 (`302 Found`, 0 errors) |
