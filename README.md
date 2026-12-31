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

### Optional PostgreSQL tests

Database tests are skipped by default. To include them, add the following line to `.env` at the repository root, using the URL of a dedicated test database.

```sh
export FACETLINE_TEST_DATABASE_URL='postgres://localhost:5432/facetline_test'
```

Run `( . ./.env && mise run test )` to load the settings for that run only. Git ignores `.env`.

For deployment, copy [deploy/example.env](deploy/example.env) to `deploy/.env` on the host and fill in the values.

See [mise.toml](mise.toml) for tool versions and task definitions.

## Documentation

[Product requirements](PRD.md) · [Architecture](ARCHITECTURE.md) · [Design](DESIGN.md) · [Specifications](docs/specs/)
