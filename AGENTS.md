# FlashMarket agent notes

- Stack: React, Vite, TypeScript, Tailwind CSS; modular Go API; PostgreSQL; Docker Compose for local database; GitHub Actions for checks.
- PostgreSQL is the source of truth. Keep backend modules focused and avoid introducing shared infrastructure without a concrete need.
- Justify any new infrastructure before adopting it. Keep secrets in local environment variables, never source files.
- At the end of each day's task, refresh HANDOFF.md with only: completed work, key files, important decisions, things that shouldn't change, verification results, unresolved issues, and next step. Remove outdated information and keep it concise. Read it when resuming work.


## Backend Engineering Standards

Before implementing or modifying backend functionality, read and follow
docs/BACKEND_STANDARDS.md.

Review all changes for security, transactional correctness, scalability,
reliability, maintainability, and testability.

Implement standards relevant to the current development phase.
Do not introduce unnecessary infrastructure or premature optimizations.
