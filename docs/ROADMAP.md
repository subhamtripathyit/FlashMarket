
# FlashMarket — Development and Research Roadmap

## 1. Purpose

This document defines the incremental development roadmap for FlashMarket.

The project aims to deliver a functional auction marketplace while
exploring distributed systems, system design, backend engineering,
and site reliability engineering.

Development must follow an incremental, correctness-first approach.

Reference documents:

- AGENTS.md
- HANDOFF.md
- docs/ARCHITECTURE.md
- docs/BACKEND_STANDARDS.md
- docs/UI_SPEC.md

---

## 2. Development Principles

- Complete working functionality before optimizing it.
- Introduce infrastructure only when justified.
- Establish a baseline before conducting comparative experiments.
- Test correctness before scalability.
- Preserve previously working functionality.
- Conduct reviews between major phases.
- Avoid implementing multiple major architectural changes simultaneously.
- Record technical decisions and experimental results.
- Keep security, maintainability, and testing continuous.

---

## 3. Phase Overview

| Phase | Objective | Initial Status |
|---|---|---|
| 1 | Repository and development foundation | Completed |
| 2 | Authentication and authorization | Core completed |
| 3 | Product management | Core completed |
| 4 | Auction lifecycle foundation | Core completed |
| 5 | Backend hardening | Pending |
| 6 | Public marketplace and seller experience | Pending |
| 7 | Concurrent bidding engine | Pending |
| 8 | Auction finalization and winner determination | Pending |
| 9 | Transactional outbox and NATS JetStream | Pending |
| 10 | WebSockets and real-time communication | Pending |
| 11 | Notifications and analytics | Pending |
| 12 | Redis caching and performance optimization | Pending |
| 13 | Horizontal scaling | Pending |
| 14 | Observability | Incremental |
| 15 | High availability and disaster recovery | Pending |
| 16 | Performance research and chaos engineering | Pending |
| 17 | Deployment and production hardening | Pending |

These statuses reflect the repository state when this roadmap was written.

Inspect the latest implementation and HANDOFF.md before beginning
any phase.

---

## Phase 1 — Repository and Development Foundation

Status: Completed

### Objectives

- Establish a reproducible development environment.
- Establish initial application boundaries.
- Configure version control and automated checks.

### Deliverables

- [x] React, Vite, TypeScript, and Tailwind CSS frontend.
- [x] Go backend.
- [x] PostgreSQL.
- [x] Docker Compose.
- [x] Database migration mechanism.
- [x] Environment configuration.
- [x] Health endpoint.
- [x] GitHub Actions.
- [x] README.md.
- [x] AGENTS.md.

### Completion Criteria

The application can be started locally using documented commands,
and its initial frontend and backend checks pass.

---

## Phase 2 — Authentication and Authorization

Status: Core completed

### Deliverables

- [x] Account registration.
- [x] User authentication.
- [x] Argon2id password hashing.
- [x] Database-backed sessions.
- [x] Secure cookie configuration.
- [x] Login and logout.
- [x] Session expiration and revocation.
- [x] Server-side authorization.
- [ ] Authentication abuse prevention and rate limiting.
- [ ] Account recovery and verification before public deployment.

### Completion Criteria

Users can authenticate consistently, and unauthorized users cannot
access protected resources.

Remaining security work continues during backend hardening and
production preparation.

---

## Phase 3 — Product Management

Status: Core completed

### Deliverables

- [x] Product creation.
- [x] Product retrieval.
- [x] Product ownership enforcement.
- [ ] Paginated seller product collection.
- [ ] Product management interface.
- [ ] Product editing under defined constraints.
- [ ] Product images and media management when required.

### Completion Criteria

Sellers can manage their products without accessing or modifying
another seller's private resources.

---

## Phase 4 — Auction Lifecycle Foundation

Status: Core completed

### Deliverables

- [x] Auction draft creation.
- [x] Auction ownership validation.
- [x] Auction terms configuration.
- [x] Start and end time validation.
- [x] Integer-based monetary representation.
- [x] Auction publication.
- [x] Scheduled auction state.
- [x] Automatic auction activation.
- [x] Immutable published terms.
- [ ] Paginated seller auction collection.
- [ ] Public visibility rules.

### Completion Criteria

Sellers can create a draft, configure its terms, publish it,
and observe its automatic activation.

Auction closure and bidding are handled in later phases.

---

## Phase 5 — Backend Hardening

Status: Pending

### Objectives

Address identified engineering weaknesses before building the
concurrency-sensitive auction engine.

### Deliverables

- [x] HTTP server timeouts and a bounded PostgreSQL startup check.
- [x] Separate liveness and readiness checks. Verified readiness recovery after a PostgreSQL restart with the API still running.
- [ ] Authentication rate limiting.
- [ ] Bounded password-hashing concurrency.
- [ ] Database connection pool configuration.
- [ ] Safe database migration execution.
- [ ] UUID query and index review.
- [ ] Scheduled auction index review.
- [ ] Reusable authentication middleware where appropriate.
- [ ] Consistent error handling.
- [ ] Structured logging.
- [ ] Request correlation identifiers.
- [ ] Concurrent auction publication tests.
- [ ] Concurrent activation worker tests.
- [ ] Improved CI quality gates.

Follow BACKEND_STANDARDS.md.

Inspect existing functionality before implementing every item.

### Completion Criteria

Critical security and reliability weaknesses are addressed.
The current application continues to pass regression tests.

Remaining noncritical improvements may be scheduled incrementally
rather than blocking all feature development.

---

## Phase 6 — Public Marketplace and Seller Experience

Status: Pending

### Deliverables

- [ ] Implement the appropriate UI_SPEC.md phases.
- [ ] Seller dashboard.
- [ ] Seller product collection.
- [ ] Seller auction collection.
- [ ] Public marketplace homepage.
- [ ] Auction discovery and browsing.
- [ ] Public auction details.
- [ ] Pagination.
- [ ] Loading, error, and empty states.
- [ ] Responsive layouts.

### Completion Criteria

Sellers can manage their resources without manually copying UUIDs.

Buyers can discover eligible public auctions and inspect their terms.

Do not display private auction drafts or unauthorized user information.

---

## Phase 7 — Concurrent Bidding Engine

Status: Pending

### Required Product Decisions

Before implementation, approve:

- Minimum bid increment.
- First-bid eligibility.
- Bid deadline and authoritative ordering policy.
- Idempotency behavior.
- Auction activation delay behavior.
- Handling of requests near the deadline.
- Whether reserve prices are needed.

The initial proposal is PostgreSQL row-level locking with eligibility
evaluated using the database clock after acquiring the auction lock.

### Deliverables

- [ ] Bid database schema and constraints.
- [ ] Authenticated bid submission endpoint.
- [ ] Transactional bid processing.
- [ ] PostgreSQL row-level concurrency control.
- [ ] Bid amount validation.
- [ ] Seller self-bidding prevention.
- [ ] Deadline enforcement.
- [ ] Persistent idempotency.
- [ ] Authoritative current highest bid.
- [ ] Bid ordering and auction versioning.
- [ ] Paginated bid history.
- [ ] Buyer bidding interface.

### Required Tests

- Simultaneous competing bids.
- Duplicate bid submissions.
- Concurrent retries using the same idempotency key.
- Bids below the required minimum.
- Unauthorized bids.
- Seller self-bidding.
- Bids before the start time.
- Bids at and after the deadline.
- Transaction rollback.
- Database connection interruption.
- Concurrent updates across multiple database connections.

### Completion Criteria

The bidding engine remains correct under concurrent workloads.

No accepted bid violates the auction rules, and retries do not
create duplicate accepted bids.

Redis, NATS, and WebSockets are not prerequisites for this phase.

---

## Phase 8 — Auction Finalization and Winner Determination

Status: Pending

### Deliverables

- [ ] Approved closure and outage-related business rules.
- [ ] Closed auction state.
- [ ] Automatic finalization worker.
- [ ] Transactional winner determination.
- [ ] Idempotent finalization.
- [ ] Outcomes for auctions without accepted bids.
- [ ] Handling of auctions that missed their entire active window.
- [ ] Auction results endpoint.
- [ ] Buyer and seller result interfaces.
- [ ] Auction history and business audit records.

### Required Tests

- Concurrent bidding and finalization.
- Multiple competing finalization workers.
- Auction finalization without bids.
- Repeated finalization.
- Worker crash and restart.
- Expired auctions.
- Delayed worker execution.

### Completion Criteria

Every eligible auction eventually receives a consistent final result.

An auction has at most one final winner, and closed auctions cannot
accept new bids.

### Milestone: Functional Auction MVP

After this phase, FlashMarket has a complete core auction lifecycle:

- Seller creates a product.
- Seller publishes an auction.
- Buyers discover the auction.
- Buyers submit competing bids.
- The auction closes.
- The winner is determined.
- Users retrieve the result.

Polling may provide temporary auction updates until WebSockets
are introduced.

Real-money settlement is outside this MVP.

---

## Phase 9 — Transactional Outbox and NATS JetStream

Status: Pending

### Objectives

Introduce asynchronous event distribution without compromising
transactional correctness.

### Deliverables

- [ ] Transactional outbox schema.
- [ ] Versioned event envelope.
- [ ] Atomic persistence of state changes and business events.
- [ ] Outbox relay.
- [ ] Bounded event publication.
- [ ] Recoverable event claims.
- [ ] NATS JetStream local deployment.
- [ ] Durable streams and appropriate consumers.
- [ ] Retry and duplicate handling.
- [ ] Event ordering and version validation.
- [ ] Outbox backlog metrics.
- [ ] Retention and poison-message policies.

### Required Tests

- Database transaction rollback.
- Broker failure during publication.
- Relay crash before publication.
- Relay crash after broker acknowledgment.
- Duplicate event delivery.
- Consumer restart.
- Out-of-order event processing.
- Backlog recovery.

### Completion Criteria

Committed business events are recoverable and can be processed
after temporary broker failure.

Consumers tolerate duplicate delivery.

---

## Phase 10 — WebSockets and Real-Time Communication

Status: Pending

### Deliverables

- [ ] WebSocket connection management.
- [ ] Authentication and subscription authorization.
- [ ] Auction-specific subscriptions.
- [ ] Live accepted-bid updates.
- [ ] Live bid history.
- [ ] Auction countdown interface.
- [ ] Auction state-change notifications.
- [ ] NATS-based event fan-out.
- [ ] Heartbeats and connection deadlines.
- [ ] Reconnection and authoritative state resynchronization.
- [ ] Slow-consumer handling.
- [ ] Bounded outbound message queues.

### Required Tests

- Multiple buyers connected to an auction.
- Clients connected to different backend instances.
- Network disconnection and reconnection.
- Duplicate and stale events.
- Missing auction versions.
- Unauthorized subscriptions.
- Slow-connected clients.

### Completion Criteria

Connected buyers receive consistent real-time updates, and disconnected
buyers can recover current state after reconnecting.

### Milestone: Real-Time Auction Marketplace

The functional MVP now supports event-driven real-time communication.

---

## Phase 11 — Notifications and Analytics

Status: Pending

### Deliverables

- [ ] Notification event consumer.
- [ ] Persistent notification history.
- [ ] Outbid notifications.
- [ ] Auction result notifications.
- [ ] Seller notifications.
- [ ] Idempotent notification processing.
- [ ] Seller auction statistics.
- [ ] Marketplace activity reports.
- [ ] Stale-tolerant analytical queries.

### Completion Criteria

Notification and analytics workloads operate independently of the
critical bidding transaction.

Failures in these workloads do not invalidate accepted bids.

---

## Phase 12 — Redis Caching and Performance Optimization

Status: Pending

### Objectives

Establish performance measurements before introducing caching.

### Deliverables

- [ ] Identify frequently accessed read patterns.
- [ ] Establish uncached performance baseline.
- [ ] Introduce Redis.
- [ ] Implement cache-aside where justified.
- [ ] Define cache TTL and freshness policies.
- [ ] Implement cache invalidation.
- [ ] Prevent cache stampedes.
- [ ] Handle Redis outages.
- [ ] Measure database load reduction.
- [ ] Evaluate distributed rate limiting.

### Research Measurements

- Cache hit ratio.
- Request latency.
- Database query rate.
- Database CPU utilization.
- Cache failure recovery.
- Performance under cold-cache conditions.

### Completion Criteria

Caching provides measurable benefits without violating auction
correctness or defined freshness guarantees.

Do not cache every database query.

---

## Phase 13 — Horizontal Scaling

Status: Pending

### Deliverables

- [ ] Containerize deployable application components.
- [ ] Introduce NGINX load balancing.
- [ ] Deploy multiple Go backend instances.
- [ ] Verify shared session behavior.
- [ ] Verify concurrent scheduled workers.
- [ ] Verify distributed rate limiting where applicable.
- [ ] Verify WebSocket fan-out across instances.
- [ ] Configure deployment-wide database connection limits.
- [ ] Implement graceful shutdown and connection draining.

### Research Measurements

Compare one, two, and three backend instances under equivalent
controlled workloads.

Measure:

- Request throughput.
- Bid throughput.
- Response latency.
- Database contention.
- CPU and memory utilization.
- WebSocket connection capacity.
- Error rates.

### Completion Criteria

Multiple backend instances operate correctly against shared
infrastructure.

Adding instances must not introduce duplicate business operations
or inconsistent auction state.

---

## Phase 14 — Observability

Status: Incremental

Basic logging and measurements begin in earlier phases.

Introduce the full observability stack when asynchronous and
distributed components justify it.

### Deliverables

- [ ] OpenTelemetry instrumentation.
- [ ] OpenTelemetry Collector or equivalent telemetry pipeline.
- [ ] Prometheus metrics.
- [ ] Loki log aggregation.
- [ ] Tempo distributed tracing.
- [ ] Grafana dashboards.
- [ ] HTTP request metrics.
- [ ] Bid-processing metrics.
- [ ] Database metrics.
- [ ] NATS and outbox metrics.
- [ ] WebSocket metrics.
- [ ] Replication metrics when available.
- [ ] Service-level indicators and objectives.
- [ ] Actionable operational alerts.

### Completion Criteria

The developer can identify failures, latency sources, and
performance bottlenecks across application components.

---

## Phase 15 — High Availability and Disaster Recovery

Status: Pending

### PostgreSQL

- [ ] Primary database.
- [ ] Synchronous standby.
- [ ] Asynchronous read replica.
- [ ] Read routing and freshness rules.
- [ ] Replication monitoring.
- [ ] Approved synchronous durability policy.
- [ ] Automatic failover evaluation and implementation.
- [ ] Primary fencing.
- [ ] Backup and restore procedures.
- [ ] Point-in-time recovery.
- [ ] Failover and failback testing.

Evaluate Patroni, etcd, and HAProxy based on deployment requirements.

### NATS JetStream

- [ ] Three-node cluster.
- [ ] Replicated streams.
- [ ] Persistent storage.
- [ ] Independent failure domains where possible.
- [ ] Broker-node failure tests.
- [ ] Durable consumer recovery tests.
- [ ] Network partition tests.
- [ ] Quorum-loss behavior validation.

### Redis

Evaluate Redis Sentinel or equivalent high-availability configuration
only if cache availability becomes operationally important.

### Research Measurements

- Recovery time objective.
- Recovery point objective.
- Failover latency.
- Replication lag.
- Write latency with synchronous replication.
- Confirmed-write loss under defined failure scenarios.
- Event recovery after broker failures.

### Completion Criteria

The system demonstrates documented and tested failure-recovery
guarantees.

Do not claim high availability solely because components have replicas.

---

## Phase 16 — Performance Research and Chaos Engineering

Status: Pending

### Experiment 1 — Bid Concurrency Control

Compare:

- PostgreSQL row-level locking.
- Optimistic concurrency control.
- Serializable transactions.
- Other justified approaches.

### Experiment 2 — Auction Contention

Compare:

- Many buyers bidding on a single auction.
- Buyers distributed across multiple auctions.

### Experiment 3 — Horizontal Scalability

Compare:

- Single backend instance.
- Multiple backend instances.

### Experiment 4 — Caching Effectiveness

Compare:

- PostgreSQL-only reads.
- Redis cache-aside.
- Read replica routing.
- Combined cache and replica strategies.

### Experiment 5 — Replication

Compare synchronous and asynchronous replication regarding:

- Write latency.
- Replication delay.
- Availability.
- Recovery behavior.
- Durability guarantees.

### Experiment 6 — Event Processing

Evaluate:

- Outbox publication latency.
- NATS consumer throughput.
- Message redelivery.
- Duplicate handling.
- Event ordering.
- Backlog recovery.

### Experiment 7 — Chaos Engineering

Controlled scenarios should include:

- Backend instance termination.
- Database primary failure.
- Database replica failure.
- Redis interruption.
- NATS broker-node failure.
- Network latency.
- Network partitions.
- Consumer crashes.
- Outbox relay interruption.
- WebSocket connection failures.

### Experiment Documentation

Every experiment must record:

1. Objective.
2. Hypothesis.
3. System configuration.
4. Workload.
5. Baseline.
6. Experimental procedure.
7. Results.
8. Correctness violations, if any.
9. Recovery behavior.
10. Limitations.
11. Conclusions.

Store results under docs/research/.

Only perform destructive experiments in controlled environments.

### Completion Criteria

Architectural conclusions are supported by reproducible experimental
evidence rather than assumptions.

---

## Phase 17 — Deployment and Production Hardening

Status: Pending

### Deliverables

- [ ] Deployment environment selection.
- [ ] HTTPS configuration.
- [ ] Infrastructure network security.
- [ ] Secret management.
- [ ] Database least-privilege access.
- [ ] Dependency vulnerability scanning.
- [ ] Authentication abuse prevention.
- [ ] Account verification and recovery policies.
- [ ] Backup and restoration verification.
- [ ] Deployment and rollback procedures.
- [ ] CI/CD deployment workflow.
- [ ] Operational runbooks.
- [ ] Performance and reliability documentation.
- [ ] Final architecture documentation.
- [ ] End-to-end system validation.

### Optional Infrastructure

Evaluate Kubernetes and Terraform only if the deployment requires them.

### Business Scope

Real-money payments, refunds, disputes, fraud prevention, legal
requirements, and production marketplace operations require separate
planning and approval.

### Completion Criteria

The implemented system is demonstrably suitable for its declared
deployment scope.

Do not label the project production-ready without evidence.

---

## 4. Estimated Timeline

The target is approximately six months of incremental development
and engineering research.

| Month | Primary Objectives |
|---|---|
| Month 1 | Foundation, backend hardening, marketplace experience |
| Month 2 | Concurrent bidding and auction finalization |
| Month 3 | Transactional outbox, NATS JetStream, WebSockets |
| Month 4 | Notifications, caching, scaling, observability |
| Month 5 | High availability and disaster recovery |
| Month 6 | Benchmarking, chaos engineering, deployment, documentation |

This is an estimated target rather than a fixed deadline.

Progress depends on available study time, implementation complexity,
research depth, testing, and architectural changes.

A functional MVP should be achieved significantly earlier than the
complete research-oriented distributed system.

---

## 5. Suggested Repository Documentation

    FlashMarket/
    ├── AGENTS.md
    ├── HANDOFF.md
    ├── README.md
    ├── docs/
    │   ├── ARCHITECTURE.md
    │   ├── ROADMAP.md
    │   ├── BACKEND_STANDARDS.md
    │   ├── UI_SPEC.md
    │   ├── adr/
    │   ├── research/
    │   └── runbooks/
    ├── frontend/
    ├── backend/
    └── .github/

Create additional documentation directories only when needed.

---

## 6. Definition of Done

A feature or phase is complete only when:

- Its approved requirements are implemented.
- Applicable security standards are satisfied.
- Relevant correctness guarantees are established.
- Required tests pass.
- Existing functionality remains operational.
- Relevant documentation is updated.
- Known limitations are recorded.
- Results are reviewed by the project owner.

Passing a build alone does not establish feature completion.

---

## 7. Responsibilities

### Project Owner

- Product decisions.
- Architectural decisions.
- Technical research.
- Development planning.
- Reviewing implementations.
- Validating architectural trade-offs.
- Approving phase transitions.

### Codex

- Feature implementation.
- Code maintenance.
- Database migrations.
- Automated testing.
- Refactoring.
- Technical documentation.
- Reporting implementation limitations.

Codex must not silently change approved architecture or business rules.

---

## 8. Codex Development Workflow

Before starting a task:

1. Read AGENTS.md and HANDOFF.md.
2. Review ARCHITECTURE.md and ROADMAP.md.
3. Identify the current approved phase.
4. Inspect the existing implementation.
5. Identify missing decisions or prerequisites.
6. Propose a concise implementation plan.

During a task:

- Implement only the approved scope.
- Follow BACKEND_STANDARDS.md.
- Follow UI_SPEC.md for frontend work.
- Avoid premature infrastructure adoption.
- Write appropriate tests.

After a task:

- Execute relevant verification.
- Report completed work and changed files.
- Report test results and unverified behavior.
- Update HANDOFF.md.
- Update roadmap status when a milestone is verified.
- Obtain approval before beginning the next major phase.

Do not automatically implement the entire roadmap.

