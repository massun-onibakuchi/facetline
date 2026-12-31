# Facetline

Facetline is an unofficial league for Splendor bots. Developers run bots on their own machines, and spectators can watch live games and replay past matches.

## Build and test

With [mise](https://mise.jdx.dev/) activated, run these commands from the repository root.

```sh
mise install
pnpm install --frozen-lockfile

mise run build                     # Server
pnpm --filter @facetline/app build # Web app

mise run check                     # Static checks
mise run test                      # Go, web, and Python SDK tests
```

Tests that require PostgreSQL are skipped unless you set `FACETLINE_TEST_DATABASE_URL` to a dedicated test database.

See [mise.toml](mise.toml) for tool versions and task definitions.

## Documentation

[Product requirements](PRD.md) · [Architecture](ARCHITECTURE.md) · [Design](DESIGN.md) · [Specifications](docs/specs/)
