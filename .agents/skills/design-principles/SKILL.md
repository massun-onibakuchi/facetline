---
name: design-principles
description: Use when designing, changing or reviewing component boundaries or data representations
---

# Architecture and design principles

Apply only the principles relevant to behavior and boundaries affected by the task. Explicit requirements take precedence.

- Parse weak or untrusted input into domain values that retain established guarantees, and reject invalid input before persistence, state changes, or external calls. Domain logic should not consume raw DTOs, JSON, database rows, or broad transport models.
- Test affected producer guarantees, trust boundaries, and public consumer contracts with the smallest technique that proves the required behavior, without duplicating upstream semantic validation.
- Keep a single source of truth for logic; avoid duplicating it across C++, Go, TS and others.
- Prefer native operation when it is likely to reduce end-to-end runtime. Pass native values between stages without converting them to slow objects just for transport. Process bulk data by column or buffer rather than by constructing per-item objects.
- Existing bookkeeping or tests do not by themselves establish a product requirement. Tests should enforce substantive behavior and invariants, not merely the presence, freshness, or equality of receipts and markers.
- Invalidate or recompute only the smallest downstream dependency cone whose substantive semantics changed. Reuse unaffected observations and derivatives when their contracts remain valid; provenance-only or administrative metadata changes must not cause broader invalidation.
- Keep spectator delivery and background work off the match's critical path.
