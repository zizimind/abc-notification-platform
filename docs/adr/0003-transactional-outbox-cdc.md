# 0003 — Transactional outbox + CDC for reliable ingest

- **Status:** Accepted
- **Date:** 2026-07

## Context

A signup must both persist the user (system of record) **and** publish a `user.created` event that
propagates to the analytical store (ClickHouse) and hot cache (Redis). Writing to Postgres and then
publishing to Kafka as two separate steps is a classic **dual-write** problem: a crash between them
loses the event or creates a phantom user, and the stores drift.

## Decision

Use the **transactional outbox** pattern with **Change Data Capture**:

- The IAM API writes the user row and an `outbox` row **in a single Postgres transaction**.
- **Debezium** tails the Postgres WAL (logical replication) and streams outbox rows to the Kafka
  topic `user.events` via the outbox event router.
- The `sync-worker` consumes `user.events` and projects into ClickHouse + Redis.

## Consequences

- **No dual-write** — the event is committed atomically with the data; either both happen or
  neither. The log is the single source of truth for propagation.
- **Replayable & recoverable** — re-consuming the topic rebuilds the projections; downstream is
  at-least-once with idempotent upserts keyed by `user_id` (ADR-0006).
- **Requires `wal_level=logical`** and a running Debezium connector (auto-registered by `make demo`).
- **Gotcha captured in code:** the outbox payload is `jsonb`; the connector must set
  `table.expand.json.payload=true` or events arrive double-encoded. Found via end-to-end testing,
  not unit tests — which is *why* the integration tier exists.
