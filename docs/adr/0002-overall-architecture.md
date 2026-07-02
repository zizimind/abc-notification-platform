# 0002 — Overall architecture: event-driven services over Kafka

- **Status:** Accepted
- **Date:** 2026-07

## Context

The platform must, at production scale (~50M users):

- ingest signups and keep a queryable, low-latency view of user attributes;
- turn a single published item into a targeted, policy-filtered fan-out to the right users;
- deliver across five channels without overrunning external providers;
- measure the full engagement funnel in near-real-time.

These concerns have very different load profiles, scaling axes, and failure modes. A single
monolith would couple them and make independent scaling and failure isolation impossible.

## Decision

Build **small, single-purpose services that communicate only through Kafka** (plus shared
datastores), organized into three slices:

1. **Identity & Ingest** — `iam-api`, `sync-worker`. Signup → Postgres (system of record) →
   CDC → ClickHouse (analytical attribute store) + Redis (hot cache).
2. **Publish, Resolve & Fan-out** — `push-api`, `resolver`, `orchestrator`, `welcome`. Campaign →
   audience resolution → per-user policy → per-channel messages.
3. **Deliver & Measure** — channel workers + `events-api`, `events-sink`, `dashboard-api`.
   Delivery, engagement ingest, funnel, live dashboard.

**Datastore roles (polyglot persistence):**

| Store | Role |
|-------|------|
| **Postgres** | System of record for users, devices, campaigns; transactional writes + outbox. |
| **ClickHouse** | Columnar attribute store for audience resolution and the engagement funnel at scale. |
| **Redis** | Hot per-user prefs/tokens, dedup keys, frequency-cap counters, per-notification status, egress token buckets, deferral scheduler. |
| **Kafka** | The backbone: every inter-service hop, and the durable buffer that makes back-pressure safe. |

**Cross-cutting** (shared `internal/` packages): env-driven config, structured JSON logging,
OpenTelemetry tracing, Prometheus metrics, graceful shutdown, a generic bounded worker pool, and
the token-bucket limiter reused for both ingress and egress.

## Consequences

- **Independent scaling & failure isolation** — each stage scales on its own axis; one slow
  consumer can't stall producers because Kafka buffers between every hop.
- **Testability** — services depend on narrow interfaces (`Producer`, `Hydrator`, `Sender`,
  `BatchSink`), so core logic is unit-tested with fakes and infra tests are a separate tier.
- **Operational uniformity** — every service exposes `/healthz` + `/metrics`, emits traces, and
  shuts down cleanly; the same container image runs all 14 binaries.
- **Cost** — more moving parts and eventual consistency between stores. Mitigated by at-least-once
  messaging with idempotent effects (ADR-0006) and CDC keeping stores in sync (ADR-0003).
- **POC scope** — single-node infra via docker-compose; the scale-out path (Kafka partitions,
  ClickHouse shards, Redis Cluster) is documented but not deployed.
