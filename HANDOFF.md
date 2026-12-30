# FlashMarket handoff

## 1. Completed work

All three publishing phases are complete. Sellers can create products, save private auction drafts and terms, confirm publication, and reload scheduled auctions with read-only terms.

## 2. Key files

- `backend/internal/migrations/sql/005_publish_auction.sql` defines scheduled status.
- `backend/internal/auctions/publish.go` checks ownership and schedules the auction under lock.
- `backend/internal/httpapi/auctions.go` and `auctions_integration_test.go` cover the route and HTTP tests.
- `frontend/src/Auctions.tsx` and `frontend/src/AuctionTerms.tsx` handle confirmation and scheduled details.

## 3. Important decisions

- Current rules require USD, positive integer cents, a future start and at least one hour of bidding time. The UI displays local times and sends UTC.
- Saving terms leaves the auction in draft. An empty POST to `/auctions/{id}/publish` schedules it using saved terms.

## 4. Things that shouldn't change

- Derive identity from the session. Check auction and product ownership in PostgreSQL and recheck time after locking. Keep scheduled terms locked.
- Add new migrations for schema changes. Keep comments clear and pause for review between phases.

## 5. Verification results

- Phase 2 passed the Go build and PostgreSQL-backed tests for ownership, publication, repeat requests and locked terms.
- Phase 3 passed TypeScript, Vite build and diff checks. Edge tests with mocked responses covered unsaved edits, cancellation, confirmation and read-only reload.

## 6. Unresolved issues

- Live browser-to-API publishing remains unverified. Saving terms can return 404 if the start time expires during the request.
- Automatic activation, bidding, closure and results are pending. Deadline and outage rules remain open.

## 7. Next step

Verify publishing and reload in the browser against local Go and PostgreSQL. Then review Scheduled → Active, including how to handle a delayed scheduler that misses the entire auction window.
