# shortenURL backend

Minimal Go scaffold for a URL shortener backend.

## Project layout

- `cmd/api`: your real backend entrypoint (you implement)
- `cmd/mockapi`: mock API server for frontend development
- `internal`: private application code (handlers, services, repositories)
- `scripts`: helper scripts for local development
- `.env.example`: environment variable template for local config

## Quick start

```bash
make tidy
make mock
```

Use `make run` for your real backend implementation in `cmd/api`.

## Suggested next steps

1. Add router and HTTP handlers under `internal`.
2. Define config loading from env vars.
3. Add storage layer (e.g. Postgres/Redis).
4. Add migrations and integration tests.
