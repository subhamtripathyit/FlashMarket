# FlashMarket — Backend Engineering Standards

## 1. Purpose

This document defines the backend engineering standards that must be
followed throughout FlashMarket's development.

Every new backend feature must prioritize:

1. Correctness
2. Security
3. Reliability
4. Maintainability
5. Performance
6. Scalability
7. Observability
8. Testability

These standards apply to both new features and modifications to existing
code. They are not a requirement to implement all future infrastructure
immediately.

---

## 2. Security Standards

### Authentication

- Preserve the existing secure session-based authentication.
- Use Argon2id for password hashing.
- Never store plaintext passwords or raw session tokens in PostgreSQL.
- Enforce session expiration and server-side revocation.
- Use HttpOnly cookies and appropriate SameSite policies.
- Require Secure cookies and HTTPS in production.
- Implement login and registration rate limiting.
- Bound concurrent expensive password-hashing operations.
- Return appropriate authentication errors without leaking sensitive
  account information.

### Authorization

- Verify permissions on every protected operation.
- Enforce resource ownership at the backend.
- Never trust user IDs, seller IDs, or permissions supplied by the client.
- Prevent unauthorized access to private products and auction drafts.
- Apply authorization to future WebSocket connections and subscriptions.
- Do not rely on frontend visibility as an authorization mechanism.

### API Security

- Validate all incoming request data.
- Use parameterized PostgreSQL queries.
- Enforce request body size limits.
- Reject malformed or unexpected request fields.
- Configure CORS explicitly.
- Protect cookie-authenticated, state-changing requests against CSRF.
- Implement endpoint-specific rate limiting.
- Avoid exposing internal errors, stack traces, or database details.

### Secret Management

- Store secrets in environment variables or approved secret managers.
- Never commit credentials, tokens, or production environment files.
- Maintain a documented .env.example file.
- Never include passwords, session tokens, or secrets in logs.

### Dependency Security

- Keep dependencies minimal.
- Review security implications before introducing dependencies.
- Run dependency vulnerability checks in CI.
- Address relevant vulnerabilities before production deployment.

---

## 3. Scalability Standards

### Application Scalability

- Maintain modular boundaries inside the Go backend.
- Avoid unnecessary microservice decomposition.
- Keep backend instances interchangeable wherever possible.
- Avoid storing authoritative business state in process memory.
- Design for horizontal scaling when workload requirements justify it.
- Bound goroutine creation and background worker concurrency.
- Use context cancellation and appropriately sized worker pools.
- Implement backpressure where workload accumulation is possible.

### Database Scalability

- Use PostgreSQL connection pooling.
- Configure connection limits according to the deployment capacity.
- Use appropriate indexes based on actual query patterns.
- Avoid unnecessary casts on indexed columns.
- Use EXPLAIN and EXPLAIN ANALYZE when investigating expensive queries
  in a suitable test environment.
- Prevent N+1 query patterns.
- Implement pagination for collection endpoints.
- Avoid unbounded result sets and unnecessary column retrieval.
- Keep transactions and lock-holding periods short.

### Caching

When Redis is introduced:

- Cache only data that permits the chosen freshness guarantees.
- Define TTL and invalidation policies.
- Prevent cache stampedes.
- Handle Redis outages without overwhelming PostgreSQL.
- Never use cached data for authoritative bid validation or winner
  determination.

### Horizontal Scaling

When multiple backend instances are introduced:

- Use an appropriate load balancer.
- Ensure scheduled jobs remain safe across concurrent instances.
- Coordinate shared resources through authoritative infrastructure.
- Review rate-limiting behavior across instances.
- Ensure WebSocket updates reach all relevant connected clients.

### Optimization Policy

Do not introduce sharding, distributed locks, additional databases,
Kubernetes, or other infrastructure without a demonstrated requirement.

Measure bottlenecks before optimizing them.

---

## 4. Transactional Correctness

PostgreSQL is the authoritative source of FlashMarket's auction state.

The following rules are mandatory:

- Monetary values must use integer minor units.
- Auction deadlines must be validated by the authoritative backend.
- Accepted bids must satisfy the auction's current rules.
- Bid acceptance and auction state updates must be atomic.
- Conflicting auction operations must use appropriate concurrency control.
- Retries must not create duplicate business operations.
- An auction must have at most one final winner.
- Closed auctions must not accept new bids.
- Redis, WebSockets, NATS, and read replicas must never override
  authoritative PostgreSQL auction state.

Use database constraints in addition to application validation.

When bidding and event publishing are implemented, save accepted bids
and their outbox records in the same transaction.

Do not claim exactly-once business processing without demonstrating
the necessary guarantees.

---

## 5. Reliability Standards

### HTTP Server

Configure appropriate:

- Header-reading timeouts.
- Request and response timeouts.
- Idle connection timeouts.
- Request size limits.
- Graceful shutdown.

Long-lived connections such as future WebSockets must have their own
appropriate connection deadlines and heartbeat policies.

### Health Checks

Provide separate endpoints for:

- Liveness: whether the application process is responding.
- Readiness: whether the application can serve its required operations.

Readiness checks should reflect essential dependencies, including
PostgreSQL.

### Background Workers

- Support context cancellation.
- Bound batch sizes and resource usage.
- Make retryable operations idempotent.
- Coordinate work safely across concurrent instances.
- Recover unfinished work after a process restart.
- Use bounded retries with appropriate backoff and jitter.

### Database Migrations

- Use version-controlled SQL migrations.
- Apply migrations in a deterministic order.
- Avoid modifying previously applied migrations.
- Use a single migration runner or an explicit locking mechanism to
  prevent concurrent migration races.
- Test migrations against existing and newly created databases.

### Failure Handling

- Handle errors explicitly.
- Never silently ignore important persistence failures.
- Avoid blind retries for non-idempotent operations.
- Preserve acknowledged business operations according to the defined
  durability guarantees.
- Design predictable behavior under dependency failures.

High availability and disaster recovery infrastructure must be introduced
and tested during the appropriate deployment phases.

---

## 6. Code Quality and Maintainability

- Follow idiomatic Go conventions.
- Format code using gofmt.
- Keep functions focused on a clear responsibility.
- Separate HTTP handlers, domain logic, and persistence concerns.
- Use meaningful function, variable, and package names.
- Centralize repeated authentication and validation behavior where useful.
- Use shared response and error-handling conventions.
- Avoid unnecessary abstraction and premature optimization.
- Document non-obvious engineering decisions.
- Remove dead code and unused dependencies.
- Preserve existing behavior unless a change is explicitly required.

---

## 7. Observability Standards

Introduce observability incrementally.

### Logging

- Prefer structured logs.
- Include request or correlation identifiers.
- Record failures with useful operational context.
- Never log secrets or sensitive authentication data.

### Metrics

Track relevant application metrics, such as:

- Request rate.
- Error rate.
- Request latency.
- Database connection pool utilization.
- Database query latency.
- Auction activation delays.

When implemented, additionally track:

- Bid acceptance and rejection rates.
- Database lock wait times.
- Outbox backlog.
- NATS consumer lag.
- WebSocket connections.
- Replication lag.

### Distributed Tracing

Introduce OpenTelemetry when tracing across operations becomes useful.

Trace critical paths such as auction creation, bid submission,
database transactions, and asynchronous event processing.

Prometheus, Grafana, Loki, and Tempo remain the planned observability
stack.

Avoid adding operational infrastructure before it provides measurable
or practical value.

---

## 8. Testing Standards

Every meaningful backend feature must include relevant tests.

### Required Testing Categories

- Unit testing.
- Database integration testing.
- API integration testing.
- Authorization testing.
- Validation and boundary testing.
- Regression testing.

### Concurrency Testing

For concurrency-sensitive features, test:

- Concurrent auction publication.
- Simultaneous auction updates.
- Overlapping background worker executions.
- Duplicate bid requests.
- Competing bids.
- Bids near auction deadlines.
- Concurrent bidding and auction finalization.

### Reliability Testing

As the architecture evolves, test:

- Application restarts.
- Database connection failures.
- Broker outages.
- Duplicate event delivery.
- Network interruptions.
- Replica lag and failover.
- Cache outages.
- Recovery after interrupted operations.

Use real PostgreSQL integration tests for database concurrency and
transaction guarantees.

The Go race detector is useful, but it does not replace database-level
concurrency tests.

---

## 9. CI/CD Quality Gates

GitHub Actions should progressively enforce:

- Go formatting checks.
- go vet.
- Unit tests.
- Integration tests.
- Go race detector tests where appropriate.
- Backend build verification.
- Dependency vulnerability checks.
- Frontend type checking and build verification.

Run large performance and chaos experiments separately in controlled
environments.

Do not claim that passing CI establishes production readiness.

---

## 10. Current Backend Improvement Priorities

Based on the current FlashMarket backend review, verify and address:

### Priority 1 — Security and Reliability

- [ ] Authentication rate limiting.
- [ ] HTTP server timeouts.
- [ ] Database readiness endpoint.
- [ ] Concurrent migration safety.

### Priority 2 — Performance and Maintainability

- [ ] Review UUID query casts and index usage.
- [ ] Review indexes for scheduled auction activation.
- [ ] Centralize repeated authentication middleware where appropriate.
- [ ] Introduce consistent structured logging.

### Priority 3 — Testing

- [ ] Concurrent auction publication tests.
- [ ] Concurrent worker execution tests.
- [ ] Additional failure and recovery tests.
- [ ] Strengthen CI quality gates.

Inspect the latest implementation before starting any item.

Do not duplicate functionality that has already been implemented.

---

## 11. Instructions for Codex

Before implementing a backend feature:

1. Read AGENTS.md and this document.
2. Review the current architecture and existing source code.
3. Identify applicable engineering standards.
4. Consider security, database correctness, and failure scenarios.
5. Identify missing tests and relevant architectural trade-offs.

During implementation:

- Preserve existing functionality.
- Follow the approved architecture.
- Avoid unnecessary dependencies.
- Do not silently weaken security or consistency guarantees.
- Flag significant architectural changes for review.
- Do not introduce advanced infrastructure prematurely.

After implementation:

- Run relevant tests and builds.
- Review the changes against this document.
- Report security, reliability, and scalability implications.
- Identify limitations and unverified behavior.
- Document any justified deviations from these standards.

This document defines continuous engineering expectations.
It does not require implementing every planned infrastructure component
in every development phase.
