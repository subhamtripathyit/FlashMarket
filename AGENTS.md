# FlashMarket agent notes

- Stack: React, Vite, TypeScript, Tailwind CSS; modular Go API; PostgreSQL; Docker Compose for local database; GitHub Actions for checks.
- PostgreSQL is the source of truth. Keep backend modules focused and avoid introducing shared infrastructure without a concrete need.
- Justify any new infrastructure before adopting it. Keep secrets in local environment variables, never source files.
