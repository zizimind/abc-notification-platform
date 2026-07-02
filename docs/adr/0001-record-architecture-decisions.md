# 0001 — Record architecture decisions

- **Status:** Accepted
- **Date:** 2026-07

## Context

This is a multi-service, event-driven system with several non-obvious design choices (CDC,
streaming resolution, egress shaping). Future readers — including reviewers of this public demo —
need to understand the reasoning, not reverse-engineer it from code.

## Decision

Use Architecture Decision Records (lightweight MADR style) checked into `docs/adr/`. Each
significant, hard-to-reverse decision gets a numbered record with context, decision, and
consequences. ADRs are immutable once accepted; a superseding decision gets a new number.

## Consequences

- New engineers ramp up from `docs/adr/` + the README rather than tribal knowledge.
- The "why" is versioned alongside the code and reviewed in the same pull requests.
- Small overhead per decision; only load-bearing choices are recorded, not every commit.
