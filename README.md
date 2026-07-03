# ABC Notification Platform

A production-grade **proof-of-concept** of a multi-channel notification platform: publish
content once, resolve exactly who should be notified across a 50-million-user base, deliver
across Web Push / live / email / mobile / SMS at a provider-safe rate, and measure the whole
funnel in real time.

Built as three composable slices — **Identity & Ingest**, **Publish, Resolve & Fan-out**, and
**Deliver & Measure** — running as 14 small Go services over Kafka, Postgres, ClickHouse, and
Redis. Everything runs locally with one command.

> **Demo honesty:** the 50M-user *resolution* and *fan-out throughput* are real. Live delivery
> targets the demo's own browsers and a local mailbox; mobile/SMS are simulated (real consumer +
> real delivery event, no paid provider). We never claim 50M real device deliveries.

---

## Quick start (one command)

**Prerequisites:** Docker + Docker Compose. (Go and k6 only needed for development/tests.)

```bash
make demo
```

This builds the app image, starts the full stack (infrastructure + all 14 services), applies
migrations, registers the CDC connector, and seeds demo users. When it finishes it prints the
URLs. Then:

```bash
make web          # serve the sign-up SPA  → http://localhost:5173
make publish      # publish a demo broadcast campaign
make logs         # tail all services
make down         # stop everything
```

| Surface | URL |
|---|---|
| Sign-up SPA | http://localhost:5173 (`make web`) |
| Admin publisher | http://localhost:5174 (`make web-admin`) |
| Engagement dashboard | open `web/dashboard.html` |
| **Swagger API docs** | http://localhost:8088 |
| Mailbox (Mailhog) | http://localhost:8025 |
| Traces (Jaeger) | http://localhost:16686 |

**HTTP APIs:** IAM `:8080` · Campaigns `:8081` · Events `:8085` · Dashboard `:8090` · Live `:8082`.
Full reference: [`api/openapi.yaml`](api/openapi.yaml) (rendered at http://localhost:8088).

---

## What it does — a 90-second tour

1. **Sign up** on the SPA. The IAM API writes the user + an outbox row in one transaction;
   Debezium (CDC) streams it to Kafka; a sync worker projects it into ClickHouse (queryable
   attributes) and Redis (hot prefs/tokens). A **welcome** notification fires automatically.
2. **Publish** a campaign (admin page or `make publish`) with a structured audience segment
   (e.g. *iView subscribers in AU on app ≥ 4.2 who engaged recently*). The Push API validates the
   segment against a field whitelist (injection-safe) and emits `campaign.created`.
3. **Resolve** — the Audience Resolver compiles the segment to parameterized ClickHouse SQL and
   **streams** matching user IDs in ≤1000-id batches (never materializing 50M rows).
4. **Orchestrate** — per user: dedup → channel selection → quiet-hours (high-priority bypass) →
   frequency cap → fan-out to per-channel Kafka topics.
5. **Deliver** — one worker per channel, each paced by a **token-bucket egress shaper** to its
   provider's QPS (Kafka is the durable queue). Web Push / live / email are real; mobile/SMS
   simulated.
6. **Measure** — every lifecycle event (`sent → delivered → opened → clicked → failed`) lands in a
   ClickHouse funnel and a Redis per-notification status; the dashboard streams the live funnel
   over SSE.

Architecture and rationale: [`docs/adr/`](docs/adr/).

---

## Architecture at a glance

```
Browser ─▶ IAM API ─▶ Postgres(+outbox) ─▶ Debezium ─▶ Kafka(user.events) ─▶ Sync ─▶ ClickHouse + Redis
                                                                                │
Admin ─▶ Push API ─▶ campaign.created ─▶ Resolver ─(stream ClickHouse)─▶ notifications ─▶ Orchestrator
                                                                                │  (dedup·channels·quiet·cap)
                                       notif.push/live/email/mobile/sms ◀───────┘
                                                │  (egress-shaped workers)
                                    deliver ─▶ notification.events ─▶ Events Sink ─▶ ClickHouse funnel + Redis status
                                                                                        │
                                                                        Dashboard API ─SSE─▶ live funnel
```

**Services (14):** `iam-api`, `sync-worker` · `push-api`, `resolver`, `orchestrator`, `welcome` ·
`events-api`, `events-sink`, `dashboard-api`, `push-worker`, `email-worker`, `live-worker`,
`mobile-worker`, `sms-worker`. Each is a thin `main` over a focused `internal/` package.

**Cross-cutting:** structured JSON logging, OpenTelemetry traces (Jaeger), Prometheus `/metrics`,
graceful shutdown, at-least-once messaging with idempotent effects, DLQs on every consumer.

---

## Tests — three tiers

| Tier | Command | Needs | Speed |
|---|---|---|---|
| **Unit** | `make test-unit` | nothing (pure logic) | seconds |
| **Integration** | `make test-integration` | running stack (`make demo`) | ~seconds |
| **Stress** | `make test-stress` | running stack + [k6](https://k6.io) | minutes |

Unit tests are the default (`go test ./...`); integration tests are gated behind the
`integration` build tag so the fast tier never touches infrastructure. Stress scripts live in
[`test/k6/`](test/k6/).

---

## Development

```bash
make build        # compile all binaries
make vet          # go vet
make test-unit    # fast unit tests
make seed USERS=1000000   # seed more users into ClickHouse
```

Run a single service against the running stack with `go run ./cmd/<service>` (host config defaults
to `localhost` ports). Configuration is entirely environment-driven — see
[`internal/config`](internal/config/config.go).

**Profiling & dashboards** (heap / CPU / goroutines + per-container CPU/mem):

```bash
make observe                 # stack + cAdvisor + Prometheus + Grafana
make heap PPROF_PORT=6064    # interactive heap profile (orchestrator)
```

Grafana http://localhost:3000 · Prometheus http://localhost:9090 · cAdvisor http://localhost:8089 ·
Traces (Jaeger) http://localhost:16686. Full guide: [`docs/OBSERVABILITY.md`](docs/OBSERVABILITY.md).

## Repository layout

```
cmd/            thin service entrypoints (one per binary)
internal/       focused packages: config, obs, ratelimit, idempotency, store, messages,
                segment, campaign, resolver, orchestrator, deliver, egress, measure, sse, …
migrations/     Postgres + ClickHouse schema
deploy/         Debezium connector, OTel + ClickHouse config
api/            OpenAPI specification
web/            sign-up SPA, admin publisher, engagement dashboard
test/           integration tests + k6 load scripts
docs/           architecture decision records + deployment guide
```

Full system design: [`docs/SYSTEM_DESIGN.md`](docs/SYSTEM_DESIGN.md).


## License

Demo / educational use.
