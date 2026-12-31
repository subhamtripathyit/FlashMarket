# FlashMarket handoff

## 1. Completed work

Activation P2 runs the bounded Scheduled → Active operation at API startup and every five seconds. Each check processes up to 100 auctions. All three publishing phases are complete. Sellers can create products, save private auction drafts and terms, confirm publication, and reload scheduled auctions with read-only terms.

## 2. Key files

- backend/internal/auctions/activation_worker.go runs the checks. backend/cmd/api/main.go starts and stops the worker.

- backend/internal/auctions/activate.go and backend/internal/migrations/sql/006_activate_auction.sql implement activation.

- `backend/internal/migrations/sql/005_publish_auction.sql` defines scheduled status.
- `backend/internal/auctions/publish.go` checks ownership and schedules the auction under lock.
- `backend/internal/httpapi/auctions.go` and `auctions_integration_test.go` cover the route and HTTP tests.
- `frontend/src/Auctions.tsx` and `frontend/src/AuctionTerms.tsx` handle confirmation and scheduled details.

## 3. Important decisions

- Activation uses PostgreSQL time. Eligible auctions satisfy start <= now < end. Expired scheduled auctions await the closing feature.

- Current rules require USD, positive integer cents, a future start and at least one hour of bidding time. The UI displays local times and sends UTC.
- Saving terms leaves the auction in draft. An empty POST to `/auctions/{id}/publish` schedules it using saved terms.

## 4. Things that shouldn't change

- Derive identity from the session. Check auction and product ownership in PostgreSQL and recheck time after locking. Keep scheduled terms locked.
- Add new migrations for schema changes. Keep comments clear and pause for review between phases.

## 5. Verification results

- Activation P2 passed the Go build and full Go suite with local PostgreSQL. Worker tests cover retry after failure and cancellation.

- Phase 2 passed the Go build and PostgreSQL-backed tests for ownership, publication, repeat requests and locked terms.
- Phase 3 passed TypeScript, Vite build and diff checks. Edge tests with mocked responses covered unsaved edits, cancellation, confirmation and read-only reload.

## 6. Unresolved issues

- Live browser-to-API publishing remains unverified. Saving terms can return 404 if the start time expires during the request.
- The active status UI, bidding, closure and results are pending. Deadline and outage rules remain open.

## 7. Next step

Review activation P2, then show Active status and verify publishing and activation against the live API in P3.
