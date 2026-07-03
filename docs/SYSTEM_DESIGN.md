# ABC Notification Platform — System Design

**Audience:** Engineering Managers · Principal Architects · Product Managers  
**Status:** Proof-of-concept (runnable locally via `make demo`)  
**Companion docs:** [Architecture Decision Records](./adr/) · [API reference](../api/openapi.yaml) · [Observability guide](./OBSERVABILITY.md)

---

## 1. Executive summary

The ABC Notification Platform is a **multi-channel notification system** that lets a product team publish one piece of content and deliver it to the right users across **Web Push, live in-app feed, email, mobile push, and SMS** — while respecting user preferences, quiet hours, frequency caps, and external provider rate limits.

It is built as **14 small Go services** communicating through **Kafka**, with **polyglot persistence** (Postgres, ClickHouse, Redis) and full observability (traces, metrics, profiling).

This document is the single entry point for leadership and architecture review. Detailed rationale for each major decision lives in the [ADRs](./adr/README.md); this doc synthesizes them into product and engineering context.

### At a glance

| Dimension | Design choice |
|-----------|---------------|
| **Scale target** | Audience resolution for ~50M users; delivery paced to provider limits |
| **Architecture** | Event-driven microservices over Kafka |
| **Consistency** | Eventual across stores; at-least-once messaging with idempotent effects |
| **Channels** | Push, live, email (real in demo) · mobile, SMS (simulated) |
| **Measurement** | Full funnel: sent → delivered → opened → clicked → failed |
| **Demo** | One command (`make demo`) · sign-up SPA with instant Web Push test |

---

## 2. Problem statement

### Product problem

Modern media and consumer apps need to reach users on **their preferred channel**, at **the right time**, without **spamming** them or **overwhelming delivery providers**. A single "new episode available" message might need to reach:

- iView subscribers in Australia on app ≥ 4.2 who were active in the last 7 days
- Via push for users who opted in, email for others, live feed for in-session users
- With quiet hours respected unless the message is urgent
- With a per-user frequency cap (e.g. max 5 notifications per day)

Doing this naïvely — one query, one send loop — fails at scale: memory blows up on large audiences, provider APIs throttle at fixed QPS, and duplicate sends erode user trust.

### Engineering problem

The system must **decouple** four concerns that have different load profiles:

1. **Identity & ingest** — signup writes, attribute sync
2. **Publish & resolve** — turn a campaign + segment into millions of user IDs
3. **Orchestrate & fan-out** — per-user policy, channel selection, dedup
4. **Deliver & measure** — provider-safe sending, engagement tracking

A monolith couples these and prevents independent scaling, failure isolation, and testing.

---

## 3. What the product does (PM view)

### User-facing capabilities

| Capability | Description | Demo surface |
|------------|-------------|--------------|
| **Sign up & preferences** | Register with email, country, product subscriptions, channel prefs | Sign-up SPA (`make web` → `:5173`) |
| **Welcome notification** | Automatic high-priority welcome on signup | Fires via `welcome` service |
| **Broadcast campaigns** | Publish to a structured audience segment | Admin publisher (`:5174`) or `make publish` |
| **Instant push test** | Enable Web Push and receive a real OS notification | "🔔 Notify me" on sign-up SPA |
| **Engagement funnel** | Live sent/delivered/opened/clicked counts | Dashboard (`web/dashboard.html`) |
| **Email delivery** | Real SMTP to local mailbox | Mailhog (`:8025`) |

### Audience targeting (segments)

Campaigns target users via a **structured segment builder** — not raw SQL. Product-facing fields include:

| Field | Example | Purpose |
|-------|---------|---------|
| `product` | has `iview` | Product subscription |
| `country` | in `AU, NZ` | Geo targeting |
| `app_version` | ≥ `4.2` | Version gating |
| `last_active_days` | ≤ `7` | Recency / re-engagement |
| `engagement` | ≥ `0.5` | Engagement score |

Segments compose with `and` / `or`. Unknown fields are rejected — injection-safe by design. See [ADR-0004](./adr/0004-streaming-audience-resolution.md).

### Per-user policy (what users experience)

Before any message is sent, the **orchestrator** applies an ordered policy pipeline:

```
1. Dedup          → already notified for this campaign? skip
2. Channel match  → user's preferred channels ∩ campaign channels
3. Quiet hours    → defer until wake time (high-priority bypasses)
4. Frequency cap  → over daily limit? suppress
5. Fan-out        → emit one message per eligible channel
```

This is the product contract: users receive relevant messages on channels they chose, not during quiet hours (unless urgent), and not beyond their cap.

### Measurement funnel

Every notification gets a deterministic ID (`nid = campaign:user:channel`). Lifecycle events advance monotonically:

```
sent → delivered → opened → clicked
                  ↘ failed
```

The dashboard counts **distinct notifications per stage**, so duplicate events from Kafka redelivery cannot inflate metrics. See [ADR-0006](./adr/0006-at-least-once-idempotency.md).

---

## 4. Architecture overview

### Three composable slices

```
┌─────────────────────────────────────────────────────────────────────────────┐
│  SLICE 1 — Identity & Ingest                                                │
│  iam-api · sync-worker                                                      │
│  Signup → Postgres (+ outbox) → CDC → Kafka → ClickHouse + Redis           │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│  SLICE 2 — Publish, Resolve & Fan-out                                       │
│  push-api · resolver · orchestrator · welcome                               │
│  Campaign → audience resolution → per-user policy → per-channel messages    │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│  SLICE 3 — Deliver & Measure                                                │
│  push/email/live/mobile/sms workers · events-api · events-sink · dashboard  │
│  Provider-paced delivery → engagement events → funnel + live dashboard      │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Service inventory (14 binaries)

| Slice | Service | Role |
|-------|---------|------|
| **Identity** | `iam-api` | Signup, Web Push registration, demo push test |
| | `sync-worker` | Project `user.events` → ClickHouse + Redis |
| **Publish** | `push-api` | Create campaigns, emit `campaign.created` |
| | `resolver` | Stream audience from ClickHouse in ≤1000-ID batches |
| | `orchestrator` | Dedup, policy, fan-out to per-channel topics |
| | `welcome` | Signup → welcome notification via shared pipeline |
| **Deliver** | `push-worker` | Web Push via VAPID/FCM |
| | `email-worker` | SMTP (Mailhog in demo) |
| | `live-worker` | In-page SSE live feed |
| | `mobile-worker` | Simulated mobile push |
| | `sms-worker` | Simulated SMS |
| **Measure** | `events-api` | Ingest open/click from clients |
| | `events-sink` | Project events → ClickHouse funnel + Redis status |
| | `dashboard-api` | SSE stream of live funnel |

See [ADR-0002](./adr/0002-overall-architecture.md) for the full decision record.

### Datastore roles

| Store | Role | Why this store |
|-------|------|----------------|
| **Postgres** | System of record: users, devices, campaigns, outbox | ACID transactions, CDC source |
| **ClickHouse** | Analytical attribute store + engagement funnel | Columnar scans at 50M-user scale |
| **Redis** | Hot cache: prefs, tokens, dedup, freq caps, egress buckets, live status | Sub-ms reads/writes, atomic ops |
| **Kafka** | Inter-service backbone + durable delivery queue | Decoupling, back-pressure, replay |

---

## 5. End-to-end flows

### Flow A — User signup (Identity slice)

```mermaid
sequenceDiagram
    participant Browser
    participant IAM as iam-api
    participant PG as Postgres
    participant CDC as Debezium
    participant Kafka
    participant Sync as sync-worker
    participant CH as ClickHouse
    participant Redis
    participant Welcome as welcome
    participant Orch as orchestrator

    Browser->>IAM: POST /v1/signup
    IAM->>PG: INSERT user and outbox row
    PG-->>CDC: WAL change
    CDC->>Kafka: user.events
    Kafka->>Sync: consume
    Sync->>CH: upsert users_attr
    Sync->>Redis: cache prefs and tokens
    Kafka->>Welcome: consume user.created
    Welcome->>Kafka: notifications batch
    Kafka->>Orch: fan-out to notif topics
    Orch->>Kafka: notif.push, email, live
```

**Key property:** No dual-write. The outbox row is committed atomically with the user row. See [ADR-0003](./adr/0003-transactional-outbox-cdc.md).

### Flow B — Broadcast campaign (Publish → Deliver)

```mermaid
sequenceDiagram
    participant Admin
    participant Push as push-api
    participant PG as Postgres
    participant Kafka
    participant Res as resolver
    participant CH as ClickHouse
    participant Orch as orchestrator
    participant Redis
    participant Worker as channel workers
    participant Provider as external provider

    Admin->>Push: POST /v1/campaigns
    Push->>PG: INSERT campaign
    Push->>Kafka: campaign.created
    Kafka->>Res: consume
    loop Stream audience in batches
        Res->>CH: parameterized SQL cursor
        Res->>Kafka: notifications batch
    end
    Kafka->>Orch: consume batch
    loop Per user in batch
        Orch->>Redis: dedup hydrate policy
        Orch->>Kafka: notif.push email live
    end
    Kafka->>Worker: consume egress-paced
    Worker->>Provider: send
    Worker->>Kafka: notification.events
```

**Key property:** The full 50M-user audience is never loaded into memory. Resolution streams; delivery is paced. See [ADR-0004](./adr/0004-streaming-audience-resolution.md) and [ADR-0005](./adr/0005-egress-rate-shaping.md).

### Flow C — Demo instant push (shortcut)

For demo reliability, the sign-up SPA can bypass audience resolution:

```
Browser → POST /v1/push/subscribe (store subscription)
Browser → POST /v1/push/test → iam-api → Kafka notif.push → push-worker → OS notification
```

This proves real Web Push end-to-end without waiting for resolver/orchestrator. **Demo-only convenience**, not the production broadcast path.

---

## 6. Kafka topic catalog

| Topic | Producer | Consumer(s) | Payload |
|-------|----------|-----------|---------|
| `user.events` | Debezium (from outbox) | `sync-worker`, `welcome` | User lifecycle events |
| `campaign.created` | `push-api` | `resolver` | Campaign + segment |
| `notifications` | `resolver`, `welcome` | `orchestrator` | Batch of user IDs (≤1000) |
| `notif.push` | `orchestrator`, `iam-api` (demo) | `push-worker` | Per-user push message |
| `notif.email` | `orchestrator` | `email-worker` | Per-user email message |
| `notif.live` | `orchestrator` | `live-worker` | Per-user live feed message |
| `notif.mobile` | `orchestrator` | `mobile-worker` | Simulated mobile |
| `notif.sms` | `orchestrator` | `sms-worker` | Simulated SMS |
| `notification.events` | All workers, `events-api` | `events-sink` | sent/delivered/opened/clicked/failed |
| `*.dlq` | Workers / consumers | Manual replay | Poison messages |

Kafka sits between **every** inter-service hop. A slow consumer cannot stall its producer — the backlog sits durably in the topic.

---

## 7. Key design decisions (Architect view)

Each decision has a full ADR. Summary for review meetings:

| # | Decision | Rationale | ADR |
|---|----------|-----------|-----|
| 1 | Event-driven services over Kafka | Independent scaling, failure isolation, testability | [0002](./adr/0002-overall-architecture.md) |
| 2 | Transactional outbox + CDC | Eliminate dual-write on signup | [0003](./adr/0003-transactional-outbox-cdc.md) |
| 3 | Stream audience resolution | Bounded memory at 50M users; injection-safe segments | [0004](./adr/0004-streaming-audience-resolution.md) |
| 4 | Token-bucket egress shaping | Never overrun FCM/SES/Twilio QPS; Kafka as queue | [0005](./adr/0005-egress-rate-shaping.md) |
| 5 | At-least-once + idempotent effects | Correct under redelivery without exactly-once cost | [0006](./adr/0006-at-least-once-idempotency.md) |

### Idempotency inventory (Architect deep-dive)

| Effect | Idempotency mechanism |
|--------|----------------------|
| User projection | Upsert keyed by `user_id` |
| Campaign dedup | Redis `SETNX dedup:{campaign}:{user}` (24h TTL), **before** freq cap |
| Frequency cap | Atomic Redis `INCR` with rolling window |
| Notification ID | Deterministic `nid = campaign:user:channel` |
| Per-notification status | Monotonic stage advance (sent < delivered < opened < clicked) |
| Funnel counts | `uniqExactIf` on `nid` per stage in ClickHouse |
| Kafka offsets | Committed only after effect succeeds or message goes to DLQ |

---

## 8. Non-functional requirements (EM view)

### Reliability

- **At-least-once delivery** across all Kafka consumers
- **DLQ on every consumer** — one poison message cannot block a topic
- **Graceful shutdown** on all services (drain in-flight, commit offsets)
- **Health checks** (`/healthz`) and **Prometheus metrics** (`/metrics`) on every service

### Observability

| Layer | Tool | Always on? |
|-------|------|------------|
| Traces | OpenTelemetry → Jaeger (`:16686`) | Yes |
| Metrics | Prometheus scrape (`/metrics`) | Yes |
| Profiling | pprof per service (`:6060–6073`) | Yes (endpoint) |
| Dashboards | Grafana + cAdvisor (`make observe`) | Opt-in overlay |

See [OBSERVABILITY.md](./OBSERVABILITY.md).

### Operability

- **Single Docker image** runs all 14 binaries (different entrypoints)
- **Env-driven config** — no hardcoded infra
- **One-command demo** (`make demo`) for local reproduction
- **Three test tiers:** unit (seconds) · integration (needs stack) · k6 stress

### Security (POC scope)

- Segment compiler **whitelist** prevents SQL injection
- Signup rate-limited (5/min/IP)
- Idempotency keys on write APIs
- VAPID keys for Web Push (generated per demo run)

Production hardening (auth, encryption at rest, secret management) is **out of POC scope**.

---

## 9. Scale-out path (Architect view)

The POC runs single-node via docker-compose. The architecture supports horizontal scaling:

| Component | Scale lever |
|-----------|-------------|
| **Kafka** | Increase partitions on `notifications`, `notif.*` topics |
| **Resolver** | Multiple consumers in same group (partition-bound) |
| **Orchestrator** | Multiple consumers; dedup/freq-cap in Redis (shared state) |
| **Channel workers** | N instances share provider QPS budget (`provider_limit / N`) |
| **ClickHouse** | Sharding for `users_attr` and funnel tables |
| **Redis** | Cluster mode for dedup, caps, egress buckets |

The egress shaper already accounts for N workers dividing the provider budget. See [ADR-0005](./adr/0005-egress-rate-shaping.md).

---

## 10. Demo honesty — what's real vs simulated

This section matters for PM and EM credibility in reviews.

| Capability | Status in demo | Notes |
|------------|----------------|-------|
| Signup + CDC + attribute sync | **Real** | Postgres → Debezium → ClickHouse + Redis |
| Audience resolution at scale | **Real** | Streams from ClickHouse; seeded with 20K users (configurable to 1M+) |
| Orchestrator policy (dedup, quiet hours, caps) | **Real** | Full pipeline, unit-tested |
| Web Push delivery | **Real** | VAPID → FCM → browser service worker → OS notification |
| Email delivery | **Real** | SMTP to Mailhog |
| Live in-app feed | **Real** | SSE from live-worker |
| Mobile push | **Simulated** | Real Kafka consumer + delivery event; no APNs/FCM mobile |
| SMS | **Simulated** | Real Kafka consumer + delivery event; no Twilio |
| 50M-user resolution throughput | **Architecturally proven** | Seeded demo uses 20K; stress tests available via `make test-stress` |
| 50M real device deliveries | **Not claimed** | Egress shaping would pace over hours/days at provider QPS |

---

## 11. Trade-offs and risks

| Trade-off | Choice | Consequence |
|-----------|--------|-------------|
| Eventual consistency | Accepted | Stores may lag seconds behind signup; mitigated by idempotent projections |
| At-least-once vs exactly-once | At-least-once + idempotent effects | Small duplicate *work* possible; duplicate *effects* prevented |
| Segment expressiveness | Whitelist-only fields | New targeting dimensions require code change + review |
| Operational complexity | 14 services + 4 stores | Mitigated by uniform observability, single image, docker-compose |
| Delivery latency on large broadcasts | Intentionally spread over time | Correct at provider QPS; visible in dashboard |
| POC infra | Single-node | Not production HA; scale-out path documented |

### Known demo caveats

- Web Push requires **Chrome** on `localhost` for reliable demo (Safari/Firefox can fail on localhost)
- VAPID keys regenerate on fresh `make demo`; browser subscriptions are reconciled in client code
- `make web` is a separate step after `make demo`

---

## 12. How to explore further

| Audience | Start here |
|----------|------------|
| **Product Manager** | Run `make demo` + `make web` → sign up → "🔔 Notify me" → `make publish` → open dashboard |
| **Engineering Manager** | Review test tiers (`make test-unit`, `make test-integration`), observability stack, ADR-0006 idempotency |
| **Principal Architect** | Read ADRs 0002–0006, trace a campaign through Kafka topics, profile orchestrator via `make heap PPROF_PORT=6064` |

### Reference links

- [README — quick start](../README.md)
- [Architecture Decision Records](./adr/README.md)
- [OpenAPI / Swagger](http://localhost:8088) (when stack is running)
- [Observability guide](./OBSERVABILITY.md)

---

## 13. Document map

```
docs/
├── SYSTEM_DESIGN.md     ← you are here (synthesis for leadership)
├── adr/
│   ├── 0002-overall-architecture.md
│   ├── 0003-transactional-outbox-cdc.md
│   ├── 0004-streaming-audience-resolution.md
│   ├── 0005-egress-rate-shaping.md
│   └── 0006-at-least-once-idempotency.md
└── OBSERVABILITY.md
```

This document is intentionally a **synthesis layer**. It does not invoke duplicate ADR content — it links to ADRs for the "why" and focuses here on the "what" and "so what" for cross-functional review.
