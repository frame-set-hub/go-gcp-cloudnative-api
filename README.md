# go-gcp-cloudnative-api

Full-stack POC — **Backend:** Go + Gin (Clean Architecture) · **Database:** GCP Cloud SQL (PostgreSQL) · **Messaging:** GCP Pub/Sub · **Frontend:** React (Vite) · **Infra:** Terraform + Cloud Run + GitHub Actions

## Documentation layout

| Layer | Purpose | Avoid |
|-------|---------|-------|
| **[README.md](./README.md)** (this file) | Single entry to the repo: overview, quick start, folder map, links to `docs/` | Pasting long content from `docs/` or duplicating full API tables |
| **[docs/](./docs/)** | In-depth **canonical** docs — architecture, flows, planning, testing, **[API Reference](./docs/api.md)** | — |
| **`frontend/README.md`** / **`backend/README.md`** | Run commands for that package + links back to `docs/` — for people who `cd` into that folder | Duplicating architecture or long API tables |
| **[execute.md](./execute.md)** | Phase / progress checklist | — |
| **[RULE.md](./RULE.md)** | Rules for updating `.md` when code changes affect structure or behavior described in docs | — |

This matches common monorepo practice: **repo home = navigation**, details live in `docs/`, subpackages have short READMEs.

## Quick start

### Prerequisites

- **Go 1.23+**
- **Node.js 20+ / npm**
- **Docker + Docker Compose** (for local PostgreSQL)
- **Terraform 1.9+** (for GCP provisioning — optional for local dev)
- **GCP project** with billing enabled (for cloud deployment — optional for local dev)

### One-time: copy env templates

From the **repository root** (defaults work for local dev — edit only if you change ports or GCP settings):

```bash
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

### Start local services

**PostgreSQL** (via Docker Compose):

```bash
docker compose up -d postgres
```

PostgreSQL on the host is **`localhost:5433`** (mapped to `5432` in the container) so it does not conflict with another Postgres already using `5432`.

**Backend** — reads `backend/.env` (`PORT`, `DATABASE_URL`, `JWT_SECRET`, `GCP_PROJECT_ID`); default listen **:8080**:

```bash
cd backend && go run ./cmd/api
```

**Frontend** — reads `frontend/.env` (`VITE_API_BASE_URL`); default dev URL **http://localhost:5173**, proxies `/api` → backend:

```bash
cd frontend && npm install && npm run dev
```

Run **all three** — register an account, create tasks, and test the Pub/Sub demo button.

### Run tests

```bash
# Backend unit tests
cd backend && go test ./... -count=1 -v

# Frontend unit tests (Vitest)
cd frontend && npm install && npm run test

# Terraform validation
cd terraform && terraform init && terraform validate
```

## Tech stack overview

| Component | Technology |
|-----------|-----------|
| Backend API | Go + Gin, Clean Architecture |
| Database | GCP Cloud SQL (PostgreSQL) via GORM |
| Messaging | GCP Pub/Sub |
| Authentication | JWT (golang-jwt) |
| Frontend | React 19 + Vite + TypeScript + Tailwind CSS |
| Containerization | Docker (multi-stage) |
| Infrastructure | Terraform (Cloud Run, Cloud SQL, Pub/Sub, IAM) |
| CI/CD | GitHub Actions → Cloud Run |

## Documentation (read more)

| Topic | Link |
|-------|------|
| Full documentation index | [docs/README.md](./docs/README.md) |
| API (endpoints + JSON) | [docs/api.md](./docs/api.md) |
| Architecture & stack & diagrams | [docs/architech.md](./docs/architech.md) |
| Future plans & trade-offs | [docs/planning.md](./docs/planning.md) |
| Testing strategy | [docs/testing.md](./docs/testing.md) |
| Progress / phases | [execute.md](./execute.md) |
| Doc–code sync rules | [RULE.md](./RULE.md) |

## Repository layout

| Folder | Description |
|--------|------------|
| [`backend/`](./backend/) | Go + Gin — `cmd/api` entry, `internal/` (domain, usecase, repository, delivery, infrastructure) |
| [`frontend/`](./frontend/) | React + Vite + TypeScript + Tailwind |
| [`terraform/`](./terraform/) | Terraform IaC — Cloud Run, Cloud SQL, Pub/Sub, IAM |
| [`.github/workflows/`](./.github/workflows/) | GitHub Actions CI/CD |
| [`docs/`](./docs/) | Design docs, API reference, architecture diagrams |
