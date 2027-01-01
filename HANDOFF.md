# FlashMarket handoff

## 1. Completed work

Accounts, owned products, auction drafts, terms, publishing, and automatic activation are complete. Sellers can watch a scheduled auction become active and reload its locked terms. Phase 5 P1 adds HTTP timeouts and a bounded startup ping. P2 adds GET /ready with a two-second PostgreSQL check and a generic 503 on failure.

## 2. Key files

- backend/internal/httpapi/readiness.go and readiness_test.go implement and test the readiness probe.

- backend/cmd/api/main.go configures HTTP and startup database deadlines. README.md lists their values.

- `backend/internal/migrations/sql/006_activate_auction.sql` and `backend/internal/auctions/activate.go` define the activation rules.
- `backend/internal/auctions/activation_worker.go` and `backend/cmd/api/main.go` run the worker with the Go API.
- `frontend/src/Auctions.tsx` polls status. `frontend/src/AuctionTerms.tsx` displays locked terms.

## 3. Important decisions

- PostgreSQL time determines activation. The start is inclusive and the end is exclusive. Auctions that miss the entire window stay scheduled for future closure handling.
- The worker checks at API startup and every five seconds, processing up to 100 auctions per check. The browser checks the open scheduled auction every five seconds and stops when it becomes active.
- Draft terms use USD, positive integer cents, a future start, and a minimum duration of one hour. Publishing locks those terms.

## 4. Things that shouldn't change

- Keep PostgreSQL authoritative. Derive seller identity from the session and preserve ownership checks and locked terms.
- Add new migrations for schema changes. Keep comments clear and pause for review between phases.

## 5. Verification results

- P2 passed the Go build and full suite with disposable PostgreSQL. Tests cover readiness success, failure, timeout, private error details staying out of HTTP responses, and liveness without a database call.

- P1 passed the Go build and full suite against disposable PostgreSQL. A live check confirmed the health response and a five-second header timeout. A stalled database check failed within the startup deadline, plus process overhead. The existing shutdown path was retained and was not exercised with a live signal.

- Go build and full Go suite passed with local PostgreSQL. Activation tests covered early, expired, and repeated checks. Worker tests covered retries and cancellation.
- TypeScript and Vite build passed. Live Edge testing against Go and disposable PostgreSQL verified publishing, automatic activation, reload, and locked terms.

## 6. Unresolved issues

- Bidding, closure, and results are pending. Bid deadline and outage rules remain open.
- Saving terms can return 404 if the start time expires during the request.

## 7. Next step

Review P2, then verify readiness recovery after stopping and restarting disposable PostgreSQL with the API running. Update the roadmap checklist after P3.
