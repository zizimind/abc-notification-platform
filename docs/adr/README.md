# Architecture Decision Records

These ADRs capture the significant, load-bearing decisions behind the ABC Notification Platform.
Each records the context, the decision, and its consequences so a new engineer can understand
*why* the system looks the way it does — not just what it does.

| # | Title | Status |
|---|-------|--------|
| [0001](0001-record-architecture-decisions.md) | Record architecture decisions | Accepted |
| [0002](0002-overall-architecture.md) | Overall architecture: event-driven services over Kafka | Accepted |
| [0003](0003-transactional-outbox-cdc.md) | Transactional outbox + CDC for reliable ingest | Accepted |
| [0004](0004-streaming-audience-resolution.md) | Stream audience resolution from ClickHouse | Accepted |
| [0005](0005-egress-rate-shaping.md) | Token-bucket egress shaping with Kafka as the queue | Accepted |
| [0006](0006-at-least-once-idempotency.md) | At-least-once delivery with idempotent effects | Accepted |

**Format:** lightweight [MADR](https://adr.github.io/madr/)-style. New decisions get the next number.
