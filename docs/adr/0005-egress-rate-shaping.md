# 0005 — Token-bucket egress shaping with Kafka as the queue

- **Status:** Accepted
- **Date:** 2026-07

## Context

External delivery providers (FCM/APNs, SES, Twilio) accept only a configured **max QPS**; exceeding
it earns provider-side throttling and `429`s. A 50M broadcast resolves and fans out far faster than
any provider will accept. This **egress** limit is fundamentally different from the **ingress** rate
limit that protects our own API from abusive clients.

## Decision

Each channel worker owns a **token-bucket egress shaper** (`internal/egress`, built on the same
Redis token-bucket limiter used for ingress) configured to that provider's QPS. The worker `Wait`s
for a token before every send and **commits its Kafka offset only after** a successful send or DLQ.
**Kafka is the queue:** the unsent backlog sits durably in the `notif.<channel>` topic while the
worker drains it at ≤ the provider limit.

## Consequences

- A broadcast far larger than a provider's rate **can never overrun it** — it is paced out, with
  Kafka absorbing the burst (pull-based back-pressure; no in-memory queue to overflow).
- **Same primitive, opposite direction** — the token bucket protects *us from clients* (ingress)
  and *providers from us* (egress). One well-tested component, two roles.
- **Horizontal scaling** is explicit: N worker instances share the provider budget, so the per-instance
  QPS is `provider_limit / instances` (documented; POC runs one instance per channel).
- Delivery latency for a large broadcast is intentionally spread over time — correct behaviour, and
  visible in the per-channel metrics and the engagement dashboard.
