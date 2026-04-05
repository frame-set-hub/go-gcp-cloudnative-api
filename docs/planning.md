# Planning & Future Design (BE + FE + Infra)

## Table of contents

- [Planning \& Future Design (BE + FE + Infra)](#planning--future-design-be--fe--infra)
  - [Table of contents](#table-of-contents)
  - [Current state (target)](#current-state-target)
  - [Short-term goals (POC scope)](#short-term-goals-poc-scope)
  - [Long-term goals (beyond POC)](#long-term-goals-beyond-poc)
  - [Scale and load](#scale-and-load)
  - [Observability](#observability)
  - [Security hardening](#security-hardening)
  - [Multi-tenancy](#multi-tenancy)
  - [Tradeoffs and stack choices](#tradeoffs-and-stack-choices)
  - [GCP cost optimization](#gcp-cost-optimization)
  - [Migration path (POC → production)](#migration-path-poc--production)
  - [Risk register](#risk-register)

## Current state (target)

- **Backend:** Go + Gin, Clean Architecture layers (domain, usecase, repository, delivery, infrastructure)
- **Database:** Cloud SQL (PostgreSQL) — users + tasks tables, JWT auth, versioned migrations
- **Messaging:** GCP Pub/Sub — publish task events, subscriber worker processes them
- **Frontend:** React (Vite) — login/register, task dashboard, Pub/Sub demo button
- **Infra:** Dockerfile, Terraform (Cloud Run + Cloud SQL + Pub/Sub), GitHub Actions CI/CD
- **Local dev:** `docker-compose.yml` with PostgreSQL — no GCP dependency for local development

## Short-term goals (POC scope)

These are the goals for the initial POC delivery:

1. **Working auth flow** — register, login, JWT middleware protecting task endpoints
2. **Full CRUD** — create, read (paginated), update status, delete tasks
3. **Pub/Sub integration** — task events published on create/status change; subscriber logs events
4. **Frontend connected** — login → dashboard showing tasks → create task → trigger Pub/Sub demo
5. **Deployable** — Dockerfile builds, Terraform provisions GCP resources, GitHub Actions deploys to Cloud Run
6. **Tested** — use case unit tests with mock repositories; handler integration tests with httptest

### Database optimization showcase

**Problem:** The `GET /api/v1/tasks` endpoint is the most frequently called. Without indexes, PostgreSQL does a sequential scan on every request.

**Direction:**
- Add composite index `(user_id, status, created_at DESC)` to cover the main query pattern
- Implement cursor-based pagination for large datasets (in addition to `OFFSET` — see `cursor` / `nextCursor` in [`api.md`](./api.md))
- Use `EXPLAIN ANALYZE` to demonstrate query plan improvements in documentation

### Pub/Sub reliability

**Problem:** If Pub/Sub publish fails, the task is already saved in DB but the event is lost.

**Direction (POC simplification):**
- Log publish errors — do not fail the HTTP request (eventual consistency)
- For production: use the **Outbox Pattern** (save event to DB in same transaction → background worker publishes → mark as sent)

## Long-term goals (beyond POC)

This section sets direction for production evolution — not immediate implementation.

### Scale and load

- **Horizontal:** Backend is stateless (JWT, no server-side sessions) — Cloud Run scales instances automatically
- **Database:** Cloud SQL supports read replicas for read-heavy workloads; connection pooling via PgBouncer or Cloud SQL proxy
- **Pub/Sub:** Scales automatically — no broker sizing needed
- **Frontend:** Static files on CDN (Cloud CDN + Cloud Storage bucket) — scales infinitely

### Observability

| Layer | Tool | Status |
|-------|------|--------|
| Structured logging | `slog` (Go 1.21+) or `zerolog` → Cloud Logging | POC: basic slog |
| Metrics | Cloud Monitoring custom metrics or Prometheus sidecar | Future |
| Tracing | OpenTelemetry → Cloud Trace | Future |
| Error tracking | Cloud Error Reporting (auto from Cloud Run logs) | Future |
| Dashboards | Cloud Monitoring dashboards or Grafana | Future |

### Security hardening

| Topic | POC | Production |
|-------|-----|------------|
| JWT secret | Env var / `.env` | Secret Manager + rotation |
| DB password | Env var / `.env` | Secret Manager + IAM auth for Cloud SQL |
| CORS | Allow `localhost:*` | Whitelist specific origins |
| Rate limiting | None | Cloud Armor or middleware (`golang.org/x/time/rate`) |
| HTTPS | Dev HTTP | Cloud Run provides TLS termination automatically |
| Input validation | Basic `validator` tags | + sanitization, SQL injection prevention (GORM parameterized by default) |
| Auth | JWT access token only | + refresh token rotation, token blacklist on logout |

### Multi-tenancy

If the system grows to serve multiple organizations:

- **Option A: Row-level isolation** — add `org_id` to all tables, filter in every query (simplest)
- **Option B: Schema-per-tenant** — each org gets a PostgreSQL schema (better isolation)
- **Option C: Database-per-tenant** — each org gets a separate Cloud SQL instance (strongest isolation, highest cost)

POC uses single-user ownership (tasks belong to `user_id`) — extending to org-level is a natural next step.

## Tradeoffs and stack choices

| Topic | Main options | Decision | Notes |
|-------|-------------|----------|-------|
| DB | Cloud SQL (PostgreSQL) vs Firestore vs Spanner | **Cloud SQL** | Relational data, SQL expertise, standard PostgreSQL — Spanner for global scale later |
| ORM | GORM vs sqlx vs pgx | **GORM** + `Raw()` escape hatch | Fast CRUD dev; hand-write critical queries |
| Queue | Pub/Sub vs Cloud Tasks vs self-hosted (Rabbit/NATS) | **Pub/Sub** | Fully managed, scales to zero, native GCP |
| Auth | JWT vs Firebase Auth vs Identity Platform | **JWT (custom)** | Demonstrates implementation skill; swap to Firebase Auth for production SSO |
| Container | Cloud Run vs GKE vs Compute Engine | **Cloud Run** | Serverless, scales to zero, cheapest for POC; GKE when K8s features needed |
| IaC | Terraform vs Pulumi vs gcloud CLI | **Terraform** | Industry standard, HCL declarative, large community |
| CI/CD | GitHub Actions vs Cloud Build | **GitHub Actions** | Code and CI in same platform; Cloud Build as alternative |
| Frontend framework | React vs Vue vs Angular | **React (Vite)** | Largest ecosystem, most job-market demand, simple for POC SPA |
| Monolith vs services | Single Go binary vs separate API + subscriber | **Single binary first** | API and subscriber in same process (goroutine); split to separate Cloud Run services when needed |

## GCP cost optimization

| Strategy | Detail |
|----------|--------|
| Cloud Run min instances = 0 | Scale to zero when idle — no cost when not in use |
| Cloud SQL smallest tier | `db-f1-micro` for POC (shared vCPU, 614MB RAM) — upgrade when needed |
| Pub/Sub | Free tier covers 10GB/month — more than enough for POC |
| Artifact Registry | Store only recent images; set lifecycle policy to delete old ones |
| Budget alerts | Set billing alerts at $5, $10, $25 to avoid surprise costs |

## Migration path (POC → production)

| Step | Action |
|------|--------|
| 1 | Move secrets to Secret Manager (DB password, JWT secret) |
| 2 | Enable Cloud SQL HA (regional) + automated backups |
| 3 | Add custom domain + Cloud CDN for frontend |
| 4 | Enable Cloud Armor (WAF, DDoS protection) |
| 5 | Add OpenTelemetry tracing + Cloud Monitoring dashboards |
| 6 | Implement refresh token rotation + token blacklist |
| 7 | Add rate limiting (middleware or Cloud Armor) |
| 8 | Split subscriber to separate Cloud Run service (if event volume grows) |
| 9 | Add read replica for Cloud SQL if read-heavy |

## Risk register

| Risk | Impact | Mitigation |
|------|--------|-----------|
| Cloud SQL cold start (first connection slow) | Latency spike on first request | Keep min 1 Cloud Run instance warm in staging/prod |
| Pub/Sub message loss | Missed task events | Outbox pattern for production (save event to DB, then publish) |
| JWT secret leak | Full auth bypass | Rotate via Secret Manager; short token expiry (15min access + refresh) |
| Terraform state drift | Infra mismatch | Remote state in GCS bucket with locking; `terraform plan` in CI before apply |
| Docker image size | Slow deploys | Multi-stage build (builder → scratch/distroless); target < 20MB |

Tracked in progress: [`../execute.md`](../execute.md)
