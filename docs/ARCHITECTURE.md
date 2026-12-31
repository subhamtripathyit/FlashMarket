
# FlashMarket — System Architecture

## 1. Project Overview

FlashMarket is a real-time distributed auction marketplace where sellers
list products and create auctions, and buyers compete through live bidding.

The project has two primary objectives:

1. Build a commercially viable auction marketplace.
2. Explore, implement, and evaluate distributed systems, backend engineering,
   scalability, reliability, and concurrency-control concepts.

The architecture must prioritize correctness, security, reliability,
maintainability, scalability, and practical business value.

This document describes both the architectural direction and the target
system. It does not imply that all components are already implemented.

---

## 2. Architecture Principles

- PostgreSQL is the authoritative source of business state.
- Correctness takes priority over performance.
- Start with a modular monolith before considering microservices.
- Scale horizontally when workload requirements justify it.
- Introduce infrastructure incrementally.
- Avoid unnecessary distributed coordination.
- Maintain clear boundaries between application modules.
- Design critical operations to be transactional and idempotent.
- Assume that infrastructure components can fail.
- Measure performance before introducing optimizations.
- Document significant architectural decisions and trade-offs.

---

## 3. Technology Stack

| Layer | Technology |
|---|---|
| Frontend | React, Vite, TypeScript, Tailwind CSS |
| Backend | Go |
| Primary database | PostgreSQL |
| Caching | Redis |
| Event streaming | NATS JetStream |
| Real-time communication | WebSockets |
| Reverse proxy / load balancing | NGINX |
| Containerization | Docker |
| Local orchestration | Docker Compose |
| CI/CD | GitHub Actions |
| Telemetry instrumentation | OpenTelemetry |
| Metrics | Prometheus |
| Logs | Loki |
| Distributed traces | Tempo |
| Visualization | Grafana |
| Load testing | k6 |
| End-to-end testing | Playwright |
| Container orchestration | Kubernetes — optional |
| Infrastructure as code | Terraform — optional |

PostgreSQL, Go, and the frontend stack form the initial application.

Other components must be introduced during their appropriate development
phases.

---

## 4. Target High-Level Architecture

```mermaid
flowchart TD
    U[Buyers and Sellers]
    F[React Frontend]
    LB[NGINX Load Balancer]

    U --> F
    F <-->|HTTPS REST API and WebSocket| LB

    LB --> B1[Go Backend Instance 1]
    LB --> B2[Go Backend Instance 2]
    LB --> B3[Go Backend Instance N]

    B1 --> PG
    B2 --> PG
    B3 --> PG

    B1 <--> R
    B2 <--> R
    B3 <--> R

    B1 --> RR
    B2 --> RR
    B3 --> RR

    subgraph Data Layer
        PG[(PostgreSQL Primary)]
        SS[(Synchronous Standby)]
        RR[(Asynchronous Read Replica)]
        R[(Redis Cache)]

        PG -->|Synchronous Replication| SS
        PG -->|Asynchronous Replication| RR
    end

    PG <-->|Read and Update Outbox| O[Transactional Outbox Relay]

    O -->|Publish Events| N

    subgraph Messaging Layer
        N[NATS JetStream Cluster]
    end

    N --> WS[WebSocket Event Consumers]
    N --> NW[Notification Worker]
    N --> AW[Analytics Worker]

    WS -->|Fan-out| B1
    WS -->|Fan-out| B2
    WS -->|Fan-out| B3

    NW -->|Persist Notifications| PG
    AW -->|Reporting Reads| RR

    B1 -.-> OT[OpenTelemetry]
    B2 -.-> OT
    B3 -.-> OT
    O -.-> OT
    NW -.-> OT
    AW -.-> OT

    OT --> P[Prometheus]
    OT --> L[Loki]
    OT --> T[Tempo]

    P --> G[Grafana]
    L --> G
    T --> G
```

This is the target architecture, not the initial deployment topology.

WebSocket event consumers may run inside each Go backend instance.
They do not initially require a separately deployed service.

OpenTelemetry instruments application operations. An OpenTelemetry
Collector or compatible telemetry pipeline may route signals to the
appropriate metrics, logs, and tracing backends.

---

## 5. Current Architecture and Implementation Status

The current implementation consists of:

- React frontend.
- Modular Go backend.
- PostgreSQL primary database.
- Docker Compose development environment.
- GitHub Actions CI.
- Version-controlled SQL migrations.

Implemented functionality includes:

- Account registration.
- Session-based authentication.
- Login and logout.
- Product creation and ownership validation.
- Auction draft creation.
- Auction terms configuration.
- Auction publication.
- Scheduled auction activation.
- Locked terms after publication.
- PostgreSQL-based integration tests.

The existing activation worker checks for due auctions at startup and
periodically thereafter.

The following remain future work:

- Public marketplace browsing.
- Concurrent bidding.
- Auction closure.
- Winner determination.
- Transactional outbox.
- NATS JetStream.
- WebSocket communication.
- Redis caching.
- PostgreSQL replication and high availability.
- Distributed observability.

The current source code and HANDOFF.md are authoritative regarding
implementation progress.

---

## 6. Backend Architecture

FlashMarket initially uses a modular Go backend.

The backend may be deployed across multiple instances without requiring
immediate decomposition into independently deployed microservices.

### Logical Modules

#### Authentication

Responsibilities:

- Account registration.
- Authentication.
- Session management.
- Authorization.
- Session expiration and revocation.

Preserve the existing Argon2id password hashing and secure,
database-backed session architecture.

#### User Management

Responsibilities:

- User profiles.
- Buyer and seller identity.
- Account information.

A user may act as both a buyer and a seller.

#### Product Management

Responsibilities:

- Product creation and retrieval.
- Seller ownership validation.
- Product collections.
- Product metadata and images when supported.

#### Auction Management

Responsibilities:

- Auction draft creation.
- Auction terms.
- Publication.
- Auction scheduling.
- Lifecycle management.
- Auction cancellation under approved business rules.

#### Bidding Engine

Responsibilities:

- Bid validation.
- Concurrent bid processing.
- Idempotency.
- Authoritative bid ordering.
- Current highest bid.
- Bid history.

This is the most correctness-sensitive module.

#### Auction Finalization

Responsibilities:

- Detect expired auctions.
- Close auctions automatically.
- Determine the final winner.
- Record auction outcomes.
- Handle auctions without accepted bids.

#### Event Processing

Responsibilities:

- Transactional outbox.
- Event publication.
- Event consumption.
- Retry and duplicate handling.

#### Notification Management

Responsibilities:

- Outbid notifications.
- Auction result notifications.
- Seller notifications.
- Notification history.

#### Analytics

Responsibilities:

- Auction activity reporting.
- Bid statistics.
- Marketplace performance reporting.
- Seller analytics.

Logical modules must not automatically become microservices.

---

## 7. Auction Domain Architecture

The planned auction lifecycle is:

```mermaid
stateDiagram-v2
    [*] --> Draft
    Draft --> Scheduled: Publish
    Scheduled --> Active: Start time reached
    Active --> Closed: End time reached
    Scheduled --> Closed: Entire window missed
    Draft --> Cancelled: Approved cancellation
    Scheduled --> Cancelled: Approved cancellation
    Closed --> [*]
    Cancelled --> [*]
```

Draft, Scheduled, and Active are currently implemented.

Closed and Cancelled are proposed future states.

### Lifecycle Rules

- Draft auctions are private and editable by their owners.
- Published auction terms become immutable.
- Only eligible auctions may accept bids.
- Auction start time is inclusive.
- Auction end time is exclusive.
- PostgreSQL time determines eligibility.
- Browser countdowns are informational rather than authoritative.
- Closed auctions cannot accept new bids.
- Finalization must occur at most once as a business operation.
- Auctions without valid bids must have no winner.

The behavior of missed auction windows, cancellation, minimum bid
increments, reserve prices, and outage-related deadlines must be
approved before implementing the associated functionality.

Do not introduce anti-sniping, automatic proxy bidding, or deadline
extensions without explicit product requirements.

Preserve the current USD, integer-cent, future-start, and minimum
one-hour duration rules until the project owner approves changes.

---

## 8. Bidding Engine Architecture

### Initial Concurrency Control Strategy

Use PostgreSQL transactions with row-level locking.

The auction row acts as the authoritative synchronization point for
competing bids and finalization.

The initial strategy uses SELECT FOR UPDATE with short transactions.

### Bid Processing Flow

```mermaid
sequenceDiagram
    participant C as Buyer
    participant A as Go Backend
    participant P as PostgreSQL

    C->>A: Submit bid and idempotency key
    A->>A: Authenticate and validate request
    A->>P: Begin transaction
    A->>P: Acquire auction lock
    P-->>A: Authoritative auction state
    A->>P: Check idempotency and database time
    A->>A: Validate bid against current state
    A->>P: Insert accepted bid
    A->>P: Update current highest bid and version
    A->>P: Insert outbox event when enabled
    A->>P: Commit transaction
    P-->>A: Commit acknowledged
    A-->>C: Authoritative bid result
```

### Required Bid Validation

- The buyer must be authenticated.
- The auction must be eligible for bidding.
- The auction must not be closed.
- The bid must arrive at the authoritative eligibility check before
  the auction deadline.
- Monetary amounts must use integer minor units.
- The currency must match the auction.
- The bid must satisfy the current bid and minimum increment rules.
- The seller must not bid on their own auction.
- Invalid or duplicate requests must not create duplicate accepted bids.

### Proposed Deadline and Fairness Policy

The initial proposed policy is to determine bid eligibility using
PostgreSQL time after obtaining the auction lock.

Concurrent bids are serialized by the database.

Accepted bids receive a monotonically increasing per-auction sequence
or version number within the same transaction.

The system must not claim strict first-come-first-served ordering based
on browser timestamps or HTTP arrival times.

This policy requires project-owner approval before implementation.

### Idempotency

Each logical bid submission must carry an idempotency key.

The backend must:

- Scope keys to the authenticated buyer and relevant operation.
- Persist the accepted operation and its key transactionally.
- Return the original result when an accepted request is retried.
- Reject reuse of a key with a different request payload.
- Prevent duplicate accepted bids under concurrent retries.
- Define how rejected requests are recorded and retried.
- Handle ambiguous commit results using the original idempotency key.

Database uniqueness constraints must enforce the required guarantees.

### Research Alternatives

Evaluate the initial row-locking approach against alternatives only
after establishing a working baseline.

Potential alternatives include:

- Optimistic concurrency control.
- PostgreSQL serializable transactions.
- Partitioned single-writer bid processors.
- Queue-based command processing.

Compare correctness, fairness, throughput, latency, contention,
recovery behavior, and operational complexity.

Redis distributed locks are not required for the initial bidding engine.

---

## 9. PostgreSQL Architecture

### Source of Truth

PostgreSQL stores authoritative business records, including:

- Users.
- Sessions.
- Products.
- Auctions and auction terms.
- Accepted bids.
- Auction outcomes.
- Notifications.
- Idempotency records.
- Audit records.
- Transactional outbox events.

Introduce tables and constraints when their associated functionality
is implemented.

### Initial Deployment

Use a single PostgreSQL instance for initial development.

Optimize query patterns, transaction duration, indexes, and connection
pooling before introducing additional database infrastructure.

### Target Deployment

```mermaid
flowchart LR
    API[Go Backend Instances]
    ANA[Analytics Worker]

    API -->|Writes and consistency-critical reads| P[(Primary)]
    P -->|Synchronous WAL replication| S[(Sync Standby)]
    P -->|Asynchronous WAL replication| R[(Async Read Replica)]

    API -->|Stale-tolerant reads| R
    ANA -->|Reporting queries| R
```

### Primary

Responsibilities:

- All authoritative writes.
- Bid processing.
- Auction lifecycle transitions.
- Session and authorization checks requiring current state.
- Consistency-critical reads.
- Outbox publication state.

### Synchronous Standby

Responsibilities:

- High availability.
- Replication of acknowledged database changes.
- Potential promotion during primary failure.

The target HA configuration should acknowledge critical commits only
after the required synchronous standby durability condition is met.

The exact synchronous commit configuration must be documented and tested.

A synchronous standby can increase write latency and may cause writes
to block when the required standby is unavailable.

Do not silently fall back to weaker durability guarantees.

Define an explicit availability-versus-durability policy before deployment.

### Asynchronous Read Replica

Responsibilities:

- Stale-tolerant marketplace reads.
- Historical public bid queries where lag is acceptable.
- Reporting and analytics.

The replica may lag behind the primary.

Never use it for:

- Authoritative bid validation.
- Winner determination.
- Authorization decisions requiring fresh state.
- Reads that must immediately reflect a successful write.

Replica lag must be monitored.

Use the primary or return a controlled error when the required
freshness guarantee cannot be satisfied.

### Failover and Disaster Recovery

Replication alone does not provide automatic failover or backups.

During the HA phase, evaluate:

- Patroni.
- Distributed configuration stores such as etcd.
- HAProxy or an equivalent primary-routing mechanism.
- Primary fencing and split-brain prevention.
- Backup and point-in-time recovery.

Select a failover solution based on demonstrated requirements.

Define and validate recovery time objectives and recovery point objectives.
Test promotion, failback, network partitions, and backup restoration.

Do not claim zero data loss unless the relevant failure assumptions
and durability guarantees have been validated.

---

## 10. Redis Caching Architecture

Redis is a performance optimization, not an authoritative database.

Use cache-aside for appropriate read-heavy operations:

```mermaid
flowchart TD
    A[Cache-eligible read request] --> R{Redis cache hit?}
    R -->|Yes| C[Return cached data]
    R -->|No| P[Read appropriate PostgreSQL node]
    P --> S[Populate cache with TTL]
    S --> C
```

Potential cache candidates:

- Public product information.
- Marketplace auction listings.
- Frequently accessed public metadata.
- Stale-tolerant dashboard summaries.

Do not route every read through Redis automatically.

### Cache Rules

- Specify freshness requirements per cached entity.
- Use appropriate TTLs.
- Invalidate or refresh affected keys after committed writes.
- Handle concurrent cache population and invalidation safely.
- Prevent cache stampedes.
- Bound fallback traffic during Redis outages.
- Avoid storing unnecessary sensitive data.

Never use cached values to make final decisions concerning:

- Bid acceptance.
- Auction winners.
- Auction deadlines.
- Critical authorization.
- Transactional business state.

Distributed rate limiting may use Redis in a later phase.

Redis high availability is optional until deployment and workload
requirements justify it.

---

## 11. Event-Driven Architecture

FlashMarket will use NATS JetStream for durable asynchronous
business-event distribution.

NATS is introduced after the core transactional auction engine is working.

Potential event subjects include:

- auctions.created
- auctions.published
- auctions.activated
- auctions.bid.accepted
- auctions.closed
- auctions.cancelled
- auctions.winner.determined

Event names and schemas must be versioned and finalized as their
corresponding features are implemented.

### Event Envelope

Events should contain:

- Unique event ID.
- Event type.
- Schema version.
- Aggregate ID.
- Aggregate version or sequence.
- Authoritative event timestamp.
- Correlation ID.
- Relevant business payload.

Do not expose private bidder information in public event payloads.

---

## 12. Transactional Outbox Architecture

Avoid independent database-write and event-publish operations that
can become inconsistent.

Instead, save business state and the corresponding outbox event in
the same PostgreSQL transaction.

```mermaid
sequenceDiagram
    participant A as Go API
    participant P as PostgreSQL
    participant O as Outbox Relay
    participant N as NATS JetStream
    participant W as Event Consumer

    A->>P: Begin transaction
    A->>P: Save business operation
    A->>P: Save outbox event
    A->>P: Commit
    P-->>A: Success
    O->>P: Claim pending outbox event
    O->>N: Publish event
    N-->>O: Publish acknowledgment
    O->>P: Mark event as published
    N->>W: Deliver event
    W->>W: Process idempotently
    W-->>N: Acknowledge
```

### Relay Requirements

- Recover pending events after restart.
- Use bounded worker concurrency.
- Coordinate multiple relay instances safely.
- Use recoverable claims or leases.
- Retry failures with backoff and jitter.
- Mark events published only after broker acknowledgment.
- Monitor backlog and publication delays.
- Establish an outbox retention policy.

A crash after broker acknowledgment but before marking the outbox
record as published can cause duplicate publication.

Consumers must support duplicate delivery.

Do not claim end-to-end exactly-once processing.

---

## 13. NATS JetStream Architecture

### Initial Deployment

Use a single NATS JetStream instance for local development.

### Target HA Deployment

```mermaid
flowchart TD
    O[Outbox Relay]

    subgraph Cluster[NATS JetStream Cluster]
        N1[NATS Node 1]
        N2[NATS Node 2]
        N3[NATS Node 3]

        N1 <--> N2
        N2 <--> N3
        N3 <--> N1
    end

    O --> Cluster
    Cluster --> W[WebSocket Event Consumers]
    Cluster --> A[Analytics Consumers]
    Cluster --> N[Notification Consumers]
```

Use a three-node cluster with three replicas for streams requiring
high availability.

Deploy nodes across independent failure domains where possible.

Design for:

- Broker-node failure.
- Consumer restart.
- Message redelivery.
- Consumer acknowledgment.
- Durable consumer state.
- Backpressure.
- Retention limits.
- Poison-message handling.
- Recovery after temporary broker unavailability.

A replicated stream requires a functioning quorum. Three nodes do
not guarantee availability during every partition or failure scenario.

### Event Ordering

Do not assume a global event ordering guarantee solves auction fairness.

Business ordering is determined by the authoritative PostgreSQL
transaction and per-auction event version.

Consumers must tolerate:

- Duplicate events.
- Stale events.
- Out-of-order processing.
- Missing events.

When necessary, consumers must reconcile with authoritative state.

### Consumer Design

Notification and analytics workers may use shared durable consumers
to distribute work among equivalent worker instances.

WebSocket gateway instances require fan-out to all relevant instances.

Do not place all WebSocket gateways into a single load-balanced
consumer group if that prevents connected clients on other instances
from receiving updates.

---

## 14. Real-Time WebSocket Architecture

WebSockets deliver real-time business updates to connected clients.

Bid submission initially remains an authenticated HTTP operation.

WebSockets are not the authoritative bidding or persistence mechanism.

```mermaid
sequenceDiagram
    participant B as Buyer
    participant A as Go API
    participant P as PostgreSQL
    participant O as Outbox Relay
    participant N as NATS
    participant W as WebSocket Gateway
    participant V as Auction Viewers

    B->>A: Submit bid
    A->>P: Commit accepted bid and outbox event
    A-->>B: Bid accepted
    O->>P: Read committed event
    O->>N: Publish event
    N->>W: Deliver bid event
    W-->>V: Broadcast auction update
```

### WebSocket Responsibilities

- Validate connection origin and authentication where required.
- Manage client connections and auction subscriptions.
- Authorize subscriptions.
- Broadcast accepted bid updates.
- Broadcast auction state changes.
- Support heartbeat and connection deadlines.
- Bound connection queues.
- Disconnect or resynchronize slow consumers.
- Handle reconnection and network interruptions.

Each Go instance manages its own connected clients.

The event distribution layer delivers relevant events to all instances.

### Reconnection and Resynchronization

Clients must retrieve authoritative auction state after reconnecting.

Use auction versions to detect stale updates and missing events.

Establish the subscription and snapshot flow carefully to prevent
events from being silently missed between the initial fetch and the
live subscription.

Do not rely on WebSockets alone for correctness.

---

## 15. Auction Finalization Architecture

A background worker identifies expired auctions and finalizes them.

Finalization must:

1. Acquire an authoritative auction lock.
2. Verify the auction deadline using PostgreSQL time.
3. Confirm that the auction has not already been finalized.
4. Determine the winner from valid accepted bids.
5. Record the final result.
6. Transition the auction to Closed.
7. Persist the corresponding outbox event when enabled.
8. Commit everything atomically.

Multiple worker instances may execute concurrently.

Use bounded batches and appropriate PostgreSQL concurrency control.

Bid processing and finalization must coordinate through compatible
locking rules.

Worker scheduling delay must not allow bids after the auction deadline.

An auction without accepted bids must close without a winner.

Missed-window and outage behavior must follow the approved auction policy.

---

## 16. Notification Architecture

Notification workers consume relevant auction events.

Planned notifications include:

- Bid accepted.
- Buyer outbid.
- Auction started.
- Auction closed.
- Auction won.
- Auction lost.

Notifications must be idempotent.

Persist user-visible notification records where required.

External email or push delivery may be added later with appropriate
retry and failure-handling policies.

Notification failures must not roll back an already accepted bid.

---

## 17. Analytics Architecture

Analytics workloads must remain separate from the critical bidding path.

The analytics module may use:

- NATS JetStream event consumption.
- PostgreSQL read replicas.
- Periodic aggregation.
- Derived reporting tables when justified.

Analytics can tolerate eventual consistency within defined limits.

Authoritative auction results must still come from PostgreSQL.

Operational application logs belong in the observability pipeline,
not on the PostgreSQL read replica.

Introduce a separate analytical database only if measurements
demonstrate that PostgreSQL is insufficient.

---

## 18. Failure Handling

| Failure | Expected Behavior |
|---|---|
| Go instance crashes | Other instances continue serving if available |
| Database transaction fails | Roll back; do not acknowledge an uncommitted bid |
| Ambiguous commit result | Retry using the same idempotency key |
| PostgreSQL primary fails | Controlled failover after HA is implemented |
| Synchronous standby fails | Follow the approved durability policy |
| Read replica lags | Use the primary when freshness is essential |
| Redis unavailable | Bounded database fallback or controlled degradation |
| NATS unavailable | Business operations can commit with durable outbox records |
| Outbox backlog grows | Alert and enforce an approved backpressure policy |
| Duplicate event | Process idempotently |
| WebSocket disconnects | Reconnect and retrieve authoritative state |
| Finalization worker fails | Another execution resumes eligible work |

The system must never silently discard an acknowledged business operation.

---

## 19. Security Architecture

Follow BACKEND_STANDARDS.md.

Architectural requirements include:

- HTTPS.
- Secure session management.
- Server-side authorization.
- CSRF protection for cookie-authenticated operations.
- Input validation.
- Endpoint-specific rate limiting.
- Database least-privilege access.
- Private infrastructure networking.
- Secret management.
- WebSocket origin and subscription validation.
- Dependency security monitoring.

PostgreSQL, Redis, and NATS must not be directly accessible from
the public internet.

Public deployment requires a completed security review.

---

## 20. Observability Architecture

Use OpenTelemetry for application instrumentation and trace propagation.

Use:

- Prometheus for metrics.
- Loki for operational logs.
- Tempo for distributed traces.
- Grafana for dashboards and visualization.

Track:

### Application Metrics

- Request throughput.
- Request latency.
- Error rate.
- Resource utilization.

### Auction Metrics

- Accepted and rejected bids.
- Bid-processing latency.
- Lock contention.
- Auction activation delay.
- Auction finalization delay.

### Infrastructure Metrics

- PostgreSQL connection pool utilization.
- Query latency.
- Replication lag.
- Redis cache hit ratio.
- NATS consumer lag.
- Outbox backlog.
- Active WebSocket connections.
- Event propagation latency.

Avoid unbounded high-cardinality metric labels, such as user IDs
and auction IDs.

Establish measurable service-level indicators and objectives after
collecting baseline measurements.

---

## 21. Testing and Research Architecture

Use:

- Go unit and integration tests.
- Real PostgreSQL concurrency tests.
- Playwright end-to-end tests.
- k6 load and stress testing.
- Controlled fault injection.

Research experiments should compare:

- Pessimistic versus optimistic concurrency control.
- Bid throughput under heavily contested auctions.
- Bid throughput across independent auctions.
- Event publication and delivery latency.
- Cache effectiveness.
- Synchronous versus asynchronous replication.
- Single-instance versus multi-instance deployments.
- Failure recovery and operational complexity.

Record the environment, workload, configuration, test duration,
results, limitations, and correctness violations for every experiment.

Never present unverified performance targets as achieved results.

---

## 22. Deployment Strategy

### Stage 1 — Development

- React frontend.
- Single Go application instance.
- Single PostgreSQL instance.
- Docker Compose.
- GitHub Actions.

### Stage 2 — Functional Marketplace

- Complete auction engine.
- Public marketplace.
- Concurrent bidding.
- Auction finalization.
- Event-based functionality.

### Stage 3 — Distributed Deployment

- NGINX load balancer.
- Multiple Go instances.
- NATS JetStream.
- WebSockets.
- Redis when justified.
- Observability.

### Stage 4 — High Availability

- PostgreSQL primary and standby.
- Asynchronous read replica.
- Replicated NATS JetStream.
- Failover and disaster recovery mechanisms.
- Chaos engineering and recovery experiments.

Kubernetes and Terraform remain optional.

Do not introduce them merely to increase the number of technologies
used by the project.

---

## 23. Architecture Decision Management

Significant decisions should be recorded using Architecture Decision
Records (ADRs).

Each ADR should include:

- Context.
- Problem.
- Alternatives considered.
- Decision.
- Justification.
- Trade-offs.
- Consequences.
- Validation or benchmarking results.

Store ADRs in docs/adr/ when needed.

Proposed architecture changes require project-owner review.

---

## 24. Scope Limitations

The initial marketplace does not require:

- Microservice decomposition.
- Database sharding.
- Multi-region active-active deployment.
- Kubernetes.
- Terraform.
- Cryptocurrency integrations.
- Real-money payment processing.
- Machine-learning recommendations.

These capabilities must not be implemented without clear business
or research requirements.

A marketplace with financial transactions would require separate
payment, dispute, fraud, compliance, and settlement designs.

---

## 25. Instructions for Codex

Before implementing any feature:

1. Read AGENTS.md.
2. Read HANDOFF.md.
3. Read this architecture document.
4. Read ROADMAP.md.
5. Follow BACKEND_STANDARDS.md and UI_SPEC.md where applicable.
6. Inspect the existing implementation.
7. Identify the current development phase.
8. Confirm unresolved business rules with the project owner.

During implementation:

- Preserve approved architectural decisions.
- Do not introduce future infrastructure prematurely.
- Protect authoritative PostgreSQL state.
- Maintain transactional correctness.
- Avoid unnecessary abstraction and dependencies.
- Handle application and infrastructure failures explicitly.

After implementation:

- Run relevant tests and builds.
- Report what was verified.
- Report limitations and unresolved issues.
- Update HANDOFF.md.
- Obtain review before proceeding to the next major phase.

