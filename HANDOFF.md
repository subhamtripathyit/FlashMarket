# FlashMarket handoff

## 1. Completed work

- Accounts/sessions, owned products, private auction drafts, and draft terms are implemented.
- Latest task: all three phases of auction terms completed (database/Go rules, API/tests, React form).
- README updated with features, routes, startup, troubleshooting, and verification limits.

## 2. Key files

- `backend/internal/migrations/sql/004_auction_terms.sql`: terms constraints.
- `backend/internal/auctions/terms.go`: validation, saving, retrieval.
- `backend/internal/httpapi/auction_terms.go`: GET/PUT auction terms.
- `backend/internal/auctions/*test.go`, `backend/internal/httpapi/auctions_integration_test.go`: validation and ownership tests.
- `frontend/src/AuctionTerms.tsx`, `frontend/src/Auctions.tsx`: terms and draft UI.
- `README.md`: run and test instructions; `AGENTS.md`: project conventions.

## 3. Important decisions

- PostgreSQL is authoritative; Go is modular; React/Vite/TypeScript/Tailwind is the UI stack.
- Working terms assumptions: USD, positive integer cents, future start, minimum one-hour duration. Review before publishing.
- Saving terms keeps status as draft. GET terms returns null when unset.
- UI uses local times and sends UTC timestamps. Seller identity comes from the session.

## 4. Things that shouldn't change

- Preserve ownership checks and existing working flows.
- Preserve applied migration history; introduce new migrations for schema changes.
- Keep code comments explanatory, changes small, and pause between requested phases.
- Keep secrets out of source. Add infrastructure only when justified.
- Refresh this handoff at the end of each day's task; keep only these seven sections, remove stale details, and stay concise.

## 5. Verification results

- Latest feature work: Go tests/build passed; PostgreSQL-backed HTTP tests passed for terms persistence, ownership, and invalid input.
- Frontend TypeScript check and Vite production build passed; diff checks passed.
- These are recorded results from the implementation turns, not a fresh test run for this handoff.
- Full browser flow remains unverified.

## 6. Unresolved issues

- Publishing, bidding, automatic lifecycle transitions, and results are not implemented.
- Confirm product rules before publishing; broader deadline and outage-fairness policies remain open.
- Terms save currently returns 404 if the start expires before the database update; consider clearer validation feedback.
- Full browser verification is still needed.

## 7. Next step

- Verify the terms UI end to end, then propose a small auction-publishing feature for review. Confirm timing/price rules before implementation and continue in agreed phases.
