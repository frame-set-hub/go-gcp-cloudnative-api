# Backend (Go API)

Clean Architecture API under `internal/`. Run from repo root: start PostgreSQL (`docker compose up -d postgres`), copy `.env.example` to `.env`, then:

```bash
go run ./cmd/api
```

API listens on `:8080`. See [`../docs/api.md`](../docs/api.md) and [`../execute.md`](../execute.md) for phases and endpoints.

Docker:

```bash
docker build -t task-api:local .
```

Set `MIGRATIONS_PATH=/app/migrations` is pre-set in the image Dockerfile.
