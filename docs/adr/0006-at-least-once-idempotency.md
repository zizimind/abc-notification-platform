# 0006 — At-least-once delivery with idempotent effects

- **Status:** Accepted
- **Date:** 2026-07

## Context

Kafka consumers, on restart or rebalance, re-process messages. Exactly-once across services and
external providers is impractical. Without care this causes duplicate notifications, inflated
funnels, and double-counted frequency caps.

## Decision

Embrace **at-least-once delivery with idempotent effects**. Every effect is keyed so that replay is
a no-op:

- **User projections** — upserts keyed by `user_id` (CDC replay is safe).
- **Campaign dedup** — the orchestrator's first pipeline step is `SETNX dedup:{campaign}:{user}`
  (TTL 24h), set **before** the frequency-cap increment, so a redelivered batch short-circuits and
  never double-counts the cap.
- **Frequency cap** — atomic Redis `INCR` with a rolling-window TTL (Lua-guarded).
- **Notification identity** — a deterministic `nid = campaign:user:channel` lets lifecycle events
  from different sources (worker `sent`, browser `opened`) key to the same notification without
  coordination.
- **Per-notification status** — a monotonic Redis upsert: a stage only ever advances
  (`sent < delivered < opened < clicked`), so out-of-order or duplicate events can't regress it.
- **Funnel** — the dashboard counts **distinct `nid` per stage** (`uniqExactIf`), so event
  redelivery cannot inflate the numbers.
- **Offsets** — committed only after effects (sink/DLQ) succeed, so a crash re-processes rather than
  loses; DLQs isolate poison messages so one bad record never blocks a topic.

## Consequences

- **Correct under redelivery and crashes** without the cost and fragility of exactly-once.
- Every consumer's effects must be idempotent — an invariant enforced by design and covered by
  tests (monotonic status, dedup-before-cap, distinct-`nid` funnel).
- A small, bounded window of duplicate *work* (not duplicate *effect*) is accepted as the price of
  availability.
