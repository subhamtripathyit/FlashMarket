# FlashMarket

FlashMarket is a real-time auction marketplace being built incrementally. Accounts, owned products, private auction drafts, and draft terms are implemented. This is a development application, not a production-ready marketplace.

## Layout

- `frontend/`: React, Vite, TypeScript, Tailwind CSS account, product, draft, and terms forms.
- `backend/cmd/api/`: Go HTTP entry point.
- `backend/internal/`: focused config, HTTP, and migration packages.
- `backend/cmd/migrate/`: database migration command.
- `compose.yaml`: local PostgreSQL.
- `.github/workflows/checks.yml`: frontend build and backend checks.

The API health endpoint reports API process reachability; it does not check PostgreSQL. PostgreSQL stores users, sessions, products, auction drafts, and optional draft terms.

## Current features

- Register, sign in, sign out, and retrieve the current account.
- Create a product and retrieve it by Product ID.
- Create a private auction draft for your own product and retrieve it by Auction ID.
- Save and retrieve the starting price, currency, start time, and end time.
- Ownership checks prevent one seller from accessing another seller's private resources.

Current working terms rules are **USD**, a positive price stored in integer cents, a future start, and a minimum duration of one hour. The frontend accepts dollar amounts and local times, converts prices to cents, and sends UTC timestamps. Published auctions keep their saved terms locked.

**Saving terms keeps an auction in draft status.** Publishing moves it to Scheduled. The Go worker checks for due auctions at API startup and every five seconds, moving up to 100 per check to Active. PostgreSQL time determines eligibility. The start is inclusive and the end is exclusive. An auction that misses its entire window stays Scheduled pending future closure handling.

Bidding, automatic closure, winner determination, WebSockets, the outbox, NATS, Redis, and replicas are future work.

## API timeouts

| Limit | Value | Scope |
| --- | --- | --- |
| Read headers | 5 seconds | Read the incoming HTTP headers. |
| Read request | 15 seconds | Read the whole HTTP request, including its body. |
| Write response | 30 seconds | Deadline for writing the HTTP response. |
| Idle connection | 60 seconds | Wait for the next request on a keep-alive connection. |
| PostgreSQL startup check | 5 seconds | Acquire a pooled connection and ping PostgreSQL before serving HTTP. |
| Graceful shutdown | 5 seconds | Allow in-flight HTTP requests to drain before closing connections. |

The HTTP limits are connection deadlines. They do not set a separate execution deadline for every handler. If the startup database check fails, the API exits. GET /health reports process liveness and does not contact PostgreSQL. GET /ready pings PostgreSQL with a two-second deadline, including pool acquisition. It returns 200 with status ready, or 503 with status not_ready and no database error details. Each probe checks PostgreSQL again. A live test against disposable PostgreSQL verified that /ready returned 200 before shutdown, 503 during the outage, and 200 again after PostgreSQL restarted. /health returned 200 throughout. The same API process stayed running.

## Windows PowerShell startup

Start Docker Desktop first. These commands are for PowerShell, not Command Prompt. From the repository root:

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
docker compose --env-file .env up -d --wait db
Get-Content .env | ForEach-Object {
    if ($_ -match '^([A-Za-z_][A-Za-z0-9_]*)=(.*)$') {
        [Environment]::SetEnvironmentVariable($matches[1], $matches[2], 'Process')
    }
}
cd backend
go run ./cmd/migrate
go run ./cmd/api
```

Run migrations successfully before starting the API. This loader supports the plain NAME=value format in the provided environment file. Repeat environment loading in each fresh backend terminal; Go does not automatically load .env.

In a second PowerShell terminal, from the repository root:

```powershell
cd frontend
npm install --no-audit --no-fund
npm run dev
```

Open http://localhost:5173. Restart the Go API after backend changes; Vite normally reloads frontend changes automatically.

### Try the current UI

1. Sign in and create a product.
2. Copy its Product ID into the auction draft form.
3. Create the draft and enter its USD price and local start/end times.
4. Save the terms and check the saved values.
5. Select **Publish auction**, review the price and times, and confirm to schedule it. This locks the terms.
6. Keep the auction open past its start time. The page checks the API about every five seconds while Scheduled and displays Active after the worker updates it. You can also reload it by Auction ID. The saved terms remain read-only.

### Troubleshooting

- **Failed to fetch:** check Docker and the API, then open http://localhost:8080/health.
- **DATABASE_URL is required:** load .env in the current backend terminal.
- **vite is not recognized:** run npm install in frontend.
- **New endpoint returns 404:** restart the Go API.
- **Origin rejected:** match FRONTEND_ORIGIN exactly, normally http://localhost:5173. Different hostnames or ports are different origins.
- Set VITE_API_URL in the frontend terminal before starting Vite if using a different API address. Vite does not automatically load the repository-root .env from the frontend directory.

## Draft and product API

Authenticated requests use the session cookie. Unsafe requests require the configured Origin. Request bodies are JSON.

| Method and route | Purpose |
| --- | --- |
| POST /products | Create a product using title and description. |
| GET /products/{id} | Retrieve your product. |
| POST /auctions | Create a draft using product_id; seller comes from the session. |
| GET /auctions/{id} | Retrieve your draft, scheduled, or active auction. |
| POST /auctions/{id}/publish | Schedule a complete draft with a future start. Send an empty body. |
| PUT /auctions/{id}/terms | Replace the complete set of terms. |
| GET /auctions/{id}/terms | Retrieve saved terms; returns {"terms": null} when unset. |

Example terms body (replace dates with future instants):

```json
{
  "currency": "USD",
  "start_price_minor": 1250,
  "starts_at": "2030-01-01T12:00:00Z",
  "ends_at": "2030-01-01T13:00:00Z"
}
```

Here 1250 means USD 12.50. Dates require RFC3339 timestamps with timezone offsets. Both terms endpoints return a terms object. Invalid input returns 400; missing authentication returns 401; missing or inaccessible drafts return 404. Saving can also return 404 if the start time expires before the database update.

## Prerequisites

Node.js 22, npm, Go 1.23 or newer, and Docker with Compose.

## Bash setup and run

From the repository root, use three terminals:

```sh
cp .env.example .env
# Edit .env and choose a local-only POSTGRES_PASSWORD.
# Set the same password in DATABASE_URL. Keep .env private.
docker compose --env-file .env up -d db
```

Load the same environment values before running the migration:

```sh
set -a
. ./.env
set +a
cd backend
go run ./cmd/migrate
```

The migration command creates its tracking table, then applies numbered `.sql` files in name order inside transactions. Migrations cover accounts, products, draft terms, publishing, and activation. Migration 006 enables Active status.

Terminal 2:

```sh
set -a
. ./.env
set +a
cd backend
go run ./cmd/api
```

Terminal 3:

```sh
cd frontend
npm install --no-audit --no-fund
npm run dev
```

Open `http://localhost:5173` to create an account or sign in. The same account may later buy and sell. The Go API must be connected to PostgreSQL before it starts. `VITE_API_URL` may be set for a different API address; Vite exposes variables beginning with `VITE_` to the browser, so never put credentials in them. Set `FRONTEND_ORIGIN` to the browser origin, and set `COOKIE_SECURE=true` when the API is served over HTTPS.

The account API provides `POST /auth/register`, `POST /auth/login`, `POST /auth/logout`, and `GET /me`. Registration and sign-in accept JSON with `email` and `password`. Passwords must contain at least 12 characters. Sessions last seven days, are stored in PostgreSQL, and use an HttpOnly cookie. Unsafe requests require an exact `Origin` match. Local development uses HTTP; public deployment requires HTTPS, abuse limits, and an email verification/recovery policy.

## Tests and builds

```sh
cd frontend && npm install --no-audit --no-fund && npm run build
cd ../backend && go test ./... && go build ./...
curl http://localhost:8080/health
```

To run the database integration test locally, set `TEST_DATABASE_URL` to a dedicated test database before `go test ./...`. CI provides a disposable PostgreSQL service for this test.

Without TEST_DATABASE_URL, database tests skip. In PowerShell, assign it with:

```powershell
$env:TEST_DATABASE_URL = "postgres://USER:PASSWORD@localhost:PORT/TEST_DATABASE?sslmode=disable"
go test -count=1 -v ./...
```

Use a dedicated disposable database: integration tests apply migrations and create test records. Tests cover sessions, ownership, draft creation, terms persistence, validation boundaries, and terms HTTP requests.

During the latest feature work, Go tests/build, PostgreSQL-backed HTTP tests, and the frontend TypeScript/build checks passed. A live Edge test against the Go API and disposable PostgreSQL verified publishing, automatic activation, reloading an active auction, and locked terms.

## Shutdown

Stop the API and Vite with Ctrl+C, then from the repository root:

```sh
docker compose --env-file .env down
```

To remove local database data as well, use `docker compose --env-file .env down -v`.
