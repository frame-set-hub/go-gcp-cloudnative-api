# Go GCP Cloud-Native API — Execution Progress

Use this file to track project progress (supports opening a new session) — **update whenever a sub-task completes**.

## Checklist

- [x] Phase 1: Project Scaffolding (Go module, folder structure, docs, .gitignore, docker-compose.yml)
- [x] Phase 2: Domain Layer (User + Task entities, value objects, domain errors — zero external deps)
- [x] Phase 3: Use Case Layer (ports/interfaces, auth use case, task use case, DTOs)
- [x] Phase 4: Repository Layer (PostgreSQL connection, GORM models, user repo, task repo, migrations)
- [x] Phase 5: Infrastructure — JWT (token generation, validation, middleware implementation)
- [x] Phase 6: Infrastructure — Pub/Sub (publisher implementing EventPublisher port, subscriber worker)
- [x] Phase 7: Delivery — HTTP Handlers (Gin router, auth handler, task handler, CORS middleware)
- [x] Phase 8: Database Optimization (composite indexes, cursor-based pagination, EXPLAIN ANALYZE proof)
- [x] Phase 9: Unit Tests (use case tests with mock repositories — auth + task + edge cases)
- [x] Phase 10: Integration Tests (repository tests with testcontainers PostgreSQL)
- [x] Phase 11: Frontend — React Setup (Vite + TypeScript + Tailwind + React Router)
- [x] Phase 12: Frontend — Auth Pages (Login, Register, JWT token management)
- [x] Phase 13: Frontend — Task Dashboard (CRUD UI, pagination, Pub/Sub demo button)
- [x] Phase 14: Docker — Backend Dockerfile (multi-stage, optimized < 20MB)
- [x] Phase 15: Terraform — IaC (Cloud Run + Cloud SQL + Pub/Sub + IAM + Secret Manager)
- [x] Phase 16: CI/CD — GitHub Actions (test → build → push → deploy to Cloud Run)
- [x] Phase 17: README & Final Documentation (quick start, env examples, deployment guide)

## Review findings (code review — 2026-04-05)

### Critical (build/deploy จะพัง)

- [x] **R1: `go.mod` ระบุ `go 1.25.0` ซึ่งไม่มีจริง** — แก้เป็น `go 1.23` + `go mod tidy`
- [x] **R2: `cloud_run.tf` มี `volumes` block ซ้ำ 2 ที่** — ลบ block ที่สองแล้ว
- [x] **R3: `router_test.go` mock — `Publish` ใช้ `args.Error(1)` และ implement `TopicID()` บน mock

### Important (คุณภาพ/ความปลอดภัย)

- [x] **R4: Cloud Run อ้าง Secret Manager** — `DATABASE_URL` + `JWT_SECRET` ผ่าน `value_source.secret_key_ref`; secret `database_url` ใน `secret_manager.tf`; IAM `secretAccessor` ใน `iam.tf`
- [x] **R5: Happy path tests** — router: register 201, get task 200/403, delete 204, list empty; use case: delete success, get task, invalid email
- [x] **R6: `topicID` ออกจาก UseCase** — `EventPublisher` มี `TopicID()`; publisher ใส่ key `topic` ใน JSON ตอน publish; `NewTaskUseCase(repo, pub, log)` สามพารามิเตอร์
- [x] **R7: tracked `.env` / `dist`** — ตรวจ `git ls-files` แล้วไม่ถูก track ใน repo นี้ (ไม่ต้อง `git rm --cached`)
- [x] **R8: redundant `idx_users_email`** — ลบจาก `000001` สำหรับติดตั้งใหม่ + migration `000003` drop สำหรับ DB เดิม
- [x] **R9: email validation** — `parseAuthEmail` (`net/mail.ParseAddress`) ใน register/login

### Nice-to-have (แนะนำเพิ่ม)

- [x] **R10: `ReadTimeout` / `WriteTimeout`** — ตั้ง 30s ใน `cmd/api/main.go`
- [ ] **R11: `usecase/parse.go` thin wrapper** — ยังคงแยกไว้ (delivery ไม่ import domain โดยตรง)
- [x] **R12: `PrivateRoute`** — `frontend/src/components/PrivateRoute.tsx` + wrap ใน `DashboardPage`

## Backlog (planned — not started)

- [ ] **Refresh token rotation** — current POC uses a single long-lived access token (24h); production needs short-lived access (15min) + refresh token stored securely
- [ ] **Outbox pattern for Pub/Sub** — current flow publishes events after DB commit; if publish fails, event is lost — implement outbox table + background publisher for guaranteed delivery
- [ ] **Cursor for non-`created_at` sorts** — keyset pagination currently applies only when `sort=created_at`
- [ ] **OpenTelemetry integration** — structured tracing for Cloud Trace, metrics for Cloud Monitoring
- [ ] **Cloud Armor + rate limiting** — WAF protection for production deployment
- [ ] **Frontend E2E tests** — Playwright tests for full auth + task flow

## Notes

| Phase | Latest detail |
|-------|---------------|
| 1 | Folder structure follows strict Clean Architecture — see [`docs/architech.md`](./docs/architech.md) |
| 2 | `internal/domain/`: `user.go` (User entity), `task.go` (Task entity + TaskStatus + Priority enums), `errors.go` (domain errors) |
| 3 | `internal/usecase/`: `ports.go` (UserRepository, TaskRepository, EventPublisher, JWTService interfaces), `auth_usecase.go`, `task_usecase.go`, `dto.go` |
| 4 | `internal/repository/`: `postgres.go` (connection), `postgres_user.go`, `postgres_task.go`; `migrations/` SQL files |
| 5 | `internal/infrastructure/auth/jwt_service.go`: HS256, configurable expiry, implements JWTService port |
| 6 | `internal/infrastructure/pubsub/publisher.go` (implements EventPublisher), `subscriber.go` (pull-based worker) |
| 7 | `internal/delivery/http/`: `router.go`, `handler/auth_handler.go`, `handler/task_handler.go`, `middleware/jwt.go`, `middleware/cors.go` |
| 8 | Migrations: `idx_tasks_user_status_created`, `idx_tasks_active`; repository keyset cursor + optional `EXPLAIN` integration test |
| 9 | `auth_usecase_test.go`, `task_usecase_test.go`; HTTP: `internal/delivery/http/router_test.go`; frontend: Vitest (`validation.test.ts`, `getApiError.test.ts`) |
| 10 | `postgres_user_test.go`, `postgres_task_test.go` — testcontainers PostgreSQL |
| 11 | Vite 8 + React 19 + TypeScript + Tailwind CSS v4 (`@tailwindcss/vite`) + React Router |
| 12 | `LoginPage.tsx`, `RegisterPage.tsx`, `useAuth.ts` hook, `api.ts` service with JWT interceptor |
| 13 | `DashboardPage.tsx`, `TaskList.tsx`, `TaskForm.tsx`, `TaskCard.tsx`, `PubSubDemo.tsx` |
| 14 | Multi-stage Dockerfile: Go builder → distroless/static; target < 20MB |
| 15 | `terraform/`: `main.tf`, `cloud_run.tf`, `cloud_sql.tf`, `pubsub.tf`, `iam.tf`, `secret_manager.tf` |
| 16 | `.github/workflows/deploy.yml`: test → docker build+push → terraform apply → Cloud Run deploy |
| 17 | Root README quick start, `.env.example` files, deployment guide |

## Run backend (dev)

```bash
docker compose up -d postgres          # start local PostgreSQL
cd backend && go run ./cmd/api
```

- API: `http://localhost:8080`
- PostgreSQL: `localhost:5433` → container `5432` (via docker-compose; avoids host port conflict with other Postgres)

## Run frontend (dev)

```bash
cd frontend && npm install && npm run dev
```

- Dev URL: `http://localhost:5173`
- Proxy: `/api` → `http://localhost:8080`

## Documentation

- Index: [`docs/README.md`](./docs/README.md) · API: [`docs/api.md`](./docs/api.md)
- Architecture: [`docs/architech.md`](./docs/architech.md) · Planning: [`docs/planning.md`](./docs/planning.md)
- Testing: [`docs/testing.md`](./docs/testing.md)
- Doc–code sync rules: [`RULE.md`](./RULE.md)
