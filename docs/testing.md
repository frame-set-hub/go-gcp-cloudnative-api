# Testing Strategy (Backend + Frontend + Infra)

## Table of contents

- [Testing Strategy (Backend + Frontend + Infra)](#testing-strategy-backend--frontend--infra)
  - [Table of contents](#table-of-contents)
  - [Current status](#current-status)
  - [Testing pyramid](#testing-pyramid)
  - [Backend — Unit tests (Use Case layer)](#backend--unit-tests-use-case-layer)
  - [Backend — Integration tests (Repository layer)](#backend--integration-tests-repository-layer)
  - [Backend — API / Handler tests](#backend--api--handler-tests)
  - [Frontend — Unit / Component](#frontend--unit--component)
  - [Infrastructure — Terraform validation](#infrastructure--terraform-validation)
  - [CI pipeline testing](#ci-pipeline-testing)
  - [Local development testing](#local-development-testing)

## Current status

| Date | Run / item | Frontend | Backend | Infra | Notes |
|------|-----------|----------|---------|-------|-------|
| 2026-04-05 | CI / local | `npm run test` + `npm run build` | `go test ./...` (use case + `router_test`); integration `-tags=integration` needs Docker | `terraform validate` in CI when Terraform installed | Integration repository tests use testcontainers; Vitest config in `vitest.config.ts` |

## Testing pyramid

| Level | Scope | Tool | Count target |
|-------|-------|------|-------------|
| **Unit** | Use case business logic (isolated from DB/GCP) | `testing` + `testify/mock` | Most tests here |
| **Integration** | Repository + real PostgreSQL (testcontainers or in-memory) | `testing` + `testcontainers-go` | Key queries |
| **API** | Handler + middleware via `httptest` | `testing` + `httptest` + `testify` | Each endpoint |
| **E2E** | Full stack (optional for POC) | Playwright or curl scripts | Smoke tests |
| **Infra** | Terraform validate + plan | `terraform validate`, `terraform plan` | Every PR |

## Backend — Unit tests (Use Case layer)

**Priority: Highest** — business logic must be tested without external dependencies.

| Test file | What is tested | Mock dependencies |
|-----------|---------------|-------------------|
| `auth_usecase_test.go` | Register (happy path, duplicate email, validation) | `MockUserRepository`, `MockJWTService` |
| | Login (happy path, wrong password, user not found) | same |
| `task_usecase_test.go` | CreateTask (happy path, validation, publish event) | `MockTaskRepository`, `MockEventPublisher` |
| | GetTasks (pagination, filtering, empty result) | `MockTaskRepository` |
| | UpdateTaskStatus (happy path, not found, not owner, publish event) | `MockTaskRepository`, `MockEventPublisher` |
| | DeleteTask (happy path, not found, not owner) | `MockTaskRepository` |

**Edge cases to cover:**

| Case | Assertion |
|------|----------|
| Register with existing email | Returns `ErrEmailAlreadyExists` |
| Login with wrong password | Returns `ErrInvalidCredentials` |
| Create task with empty title | Returns validation error |
| Update task owned by another user | Returns `ErrForbidden` |
| Pub/Sub publish failure on create | Task still saved (eventual consistency); error logged |
| GetTasks with no results | Returns empty slice (not nil), pagination `total = 0` |
| Password hashing | bcrypt output is not plaintext; verify round-trip |

**Example test structure:**

```go
func TestCreateTask_Success(t *testing.T) {
    mockRepo := new(MockTaskRepository)
    mockPub := new(MockEventPublisher) // must implement EventPublisher.TopicID() string
    uc := usecase.NewTaskUseCase(mockRepo, mockPub, slog.Default())

    mockRepo.On("Save", mock.Anything).Return(nil)
    mockPub.On("Publish", mock.Anything, mock.Anything, mock.Anything).Return("mid", nil)

    task, err := uc.CreateTask(ctx, userID, dto)

    assert.NoError(t, err)
    assert.Equal(t, "todo", task.Status)
    mockRepo.AssertCalled(t, "Save", mock.Anything)
    mockPub.AssertCalled(t, "Publish", "task.created", mock.Anything)
}
```

**Run command:**

```bash
cd backend && go test ./internal/usecase/... -count=1 -v
```

## Backend — Integration tests (Repository layer)

Tests repository implementations against a real PostgreSQL instance (via testcontainers or Docker Compose test database).

| Test file | What is tested |
|-----------|---------------|
| `postgres_user_test.go` | Create, FindByEmail, duplicate email constraint |
| `postgres_task_test.go` | Save, FindByUserID (pagination, filter, sort), FindByID, UpdateStatus, Delete |

**Database optimization validation:**

| Test | What it proves |
|------|---------------|
| `TestFindByUserID_UsesIndex` | `EXPLAIN ANALYZE` shows index scan (not seq scan) for user task listing |
| `TestPagination_LargeDataset` | Insert 1000 rows → query page 50 → response time < threshold |
| `TestCursorPagination` | Cursor-based query returns correct page with stable ordering |

**Run command:**

```bash
cd backend && go test ./internal/repository/... -count=1 -v -tags=integration
```

Requires Docker running (testcontainers spins up PostgreSQL automatically).

## Backend — API / Handler tests

HTTP-level tests with Gin in test mode, real JWT signing (`internal/infrastructure/auth`), and mocked repository / publisher ports.

| Test file | What is covered |
|-----------|----------------|
| `internal/delivery/http/router_test.go` | Login 200 + JWT; `GET /tasks` with JWT → 200; without JWT → 401; register 201 / duplicate → 409; `GET /tasks/:id` 200 & 403; `DELETE /tasks/:id` 204; empty list pagination `total=0` |

**Still optional / backlog:** Pub/Sub demo route, malformed/expired JWT edge cases, PATCH task flows — add to `router_test.go` or `handler/*_test.go` as needed.

**Run command:**

```bash
cd backend && go test ./internal/delivery/... -count=1 -v
```

## Frontend — Unit / Component

**Config:** `vitest.config.ts` (jsdom + `src/test/setup.ts` with `@testing-library/jest-dom/vitest`). Vite app config stays in `vite.config.ts`.

| Test file | What is tested | Tool |
|-----------|----------------|------|
| `src/utils/validation.test.ts` | `looksLikeEmail` (trim, TLD, empty) | Vitest |
| `src/services/getApiError.test.ts` | `getApiError` — API envelope, `ERR_NETWORK`, 401 fallback, generic `Error` | Vitest |

| Backlog | Tool |
|---------|------|
| `useAuth` / `useTasks`, `TaskForm`, `LoginPage` / `RegisterPage` | Vitest + React Testing Library (add `@testing-library/react` when you add these suites) |

**Run:**

```bash
cd frontend && npm install && npm run test
```

**Watch mode (local):** `npm run test:watch`

## Infrastructure — Terraform validation

| Check | Command | When |
|-------|---------|------|
| Syntax validation | `terraform validate` | Every PR (CI) |
| Plan (dry run) | `terraform plan -var-file=terraform.tfvars` | Every PR (CI) — shows what would change |
| Format check | `terraform fmt -check` | Every PR (CI) |
| Apply | `terraform apply -auto-approve` | Main branch merge only (CD) |

## CI pipeline testing

GitHub Actions `deploy.yml` should run tests in this order:

```
Job 1 (parallel):
  - cd backend && go test ./... -count=1
  - cd frontend && npm ci && npm run test && npm run build
  - cd terraform && terraform init && terraform validate

Job 2 (after Job 1 passes):
  - Docker build
  - Push to Artifact Registry
  - Deploy to Cloud Run
```

## Local development testing

**Backend (with local PostgreSQL via docker-compose):**

```bash
docker compose up -d postgres    # start PostgreSQL only
cd backend && go test ./... -count=1 -v
```

**Frontend:**

```bash
cd frontend && npm install && npm run test
```

**Full stack (manual smoke test):**

```bash
docker compose up -d             # PostgreSQL + backend + frontend
# Open http://localhost:5173 → register → create tasks → verify Pub/Sub logs
docker compose logs -f backend   # check Pub/Sub subscriber output
```
