# 0004 — Stream audience resolution from ClickHouse

- **Status:** Accepted
- **Date:** 2026-07

## Context

Publishing to "all iView subscribers in AU on app ≥ 4.2" can match tens of millions of users.
Loading the whole audience into memory, or handing a 25M-row result to the orchestrator in one
message, would blow memory and create a huge unit of work that can't be retried or paced.

We also must accept audience predicates from an admin UI without opening an SQL-injection hole.

## Decision

- **Segment compiler** (`internal/segment`): a recursive `{field, op, value}` / `{and|or: [...]}`
  predicate compiles to **parameterized ClickHouse SQL** against a **field whitelist**. Unknown
  fields/ops are rejected; values are always bound as parameters, never interpolated. Derived
  fields (e.g. `last_active_days` → `dateDiff('day', last_active_at, now())`) map to trusted SQL
  expressions, still with bound values.
- **Streaming resolver** (`internal/resolver`): runs the query with a **row cursor**, accumulates
  IDs into **≤1000-id batches**, and emits each batch to Kafka as it goes. The full audience is
  never materialized in memory.

## Consequences

- **Bounded memory & work** regardless of audience size; a 50M broadcast streams safely.
- **Injection-safe by construction** — the compiler cannot emit attacker-controlled SQL structure.
- **Natural back-pressure** — batches flow to Kafka; the orchestrator drains at its own pace.
- **Idempotent restarts** — the resolver commits its consumer offset only after the full scan is
  streamed; a mid-scan crash re-resolves, and orchestrator dedup absorbs the overlap (ADR-0006).
- Segment expressiveness is intentionally limited to the whitelist; new fields are a deliberate,
  reviewed addition.
