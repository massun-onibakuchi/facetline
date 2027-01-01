# AGENTS.md

Facetline is an open competitive arena for Splendor AI and human.
Facetline aims to become the Splendor equivalent of Floodgate for Shogi, Lichess for Chess or RiichiLab for Mahjong.
This is a monorepo containing the core SDK packages, frontend and backend.

## Development


## Production environment

- 2 vCPU with 8 GB RAM for initial release; move to a larger type when load asks for it
- Never use GPU instance for backend

## Spectators environment support

- Windows/MacOS/Linux/iOS/Android and any normal devices
- firefox/chromium/edge/safari

## Design stance
- **End-state-first.** Implement and document the target state as if it had always existed.
  No compatibility shims, deprecation paths, or legacy-only code paths unless explicitly
  requested.
- **Engine ownership.** `engine/` (Go) is the game's source of truth: rules, legal actions,
  clocks, eliminations, placements, records and observations. Put rule changes there and
  nowhere else. `extern/splendor-game` (C++) is the differential-test oracle, never a
  runtime dependency of the server.
- **Small surfaces.** Modules are private by default, organized
  around one business capability. No test-only helpers on a public API.
- **High Performance** Core logic implemented for lightning-fast state transitions and rollouts.

## Docs

See [CONCEPT.md](CONCEPT.md) for the product vision and the source of truth for each decision:
[PRD.md](PRD.md) for product requirements, [ARCHITECTURE.md](ARCHITECTURE.md) for system boundaries
and data flow, and [DESIGN.md](DESIGN.md) for UI and interaction design.

Unless asked for a specific doc change, add or edit Markdown or reports
only to repair a statement your change made false. Repair by deleting the statement unless it states an
intended contract; then update it in place.

## Working agreement

- Built-in subagents are limited to review, web research, or context-heavy task.
- Split work when a non-mechanical change would exceed roughly 2,000 changed lines, or 1,000
  lines of complex logic excluding tests. Split along real dependencies, not line counts.
