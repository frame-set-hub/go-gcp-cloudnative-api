<p align="center">
  <h2 align="center">Go GCP Cloud-Native API</h2>
  <p align="center">
    Full-stack POC — <strong>Go + Gin</strong> backend with strict Clean Architecture, <strong>GCP Cloud SQL / Pub/Sub / Cloud Run</strong>, and a <strong>React</strong> frontend.
  </p>
  <p align="center">
    <img src="https://img.shields.io/badge/Go-1.23+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
    <img src="https://img.shields.io/badge/Gin-1.10-00ADD8?style=for-the-badge" alt="Gin" />
    <img src="https://img.shields.io/badge/PostgreSQL-16-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL" />
    <img src="https://img.shields.io/badge/GCP-Cloud_Run-4285F4?style=for-the-badge&logo=googlecloud&logoColor=white" alt="GCP Cloud Run" />
    <img src="https://img.shields.io/badge/GCP-Pub/Sub-4285F4?style=for-the-badge&logo=googlecloud&logoColor=white" alt="GCP Pub/Sub" />
    <img src="https://img.shields.io/badge/GCP-Cloud_SQL-4285F4?style=for-the-badge&logo=googlecloud&logoColor=white" alt="GCP Cloud SQL" />
    <img src="https://img.shields.io/badge/React-19-61DAFB?style=for-the-badge&logo=react&logoColor=black" alt="React" />
    <img src="https://img.shields.io/badge/Vite-6-646CFF?style=for-the-badge&logo=vite&logoColor=white" alt="Vite" />
    <img src="https://img.shields.io/badge/Terraform-1.9-844FBA?style=for-the-badge&logo=terraform&logoColor=white" alt="Terraform" />
  </p>
</p>

---

# Architecture & Tech Stack (Full Stack)

## Table of contents

- [Architecture \& Tech Stack (Full Stack)](#architecture--tech-stack-full-stack)
  - [Table of contents](#table-of-contents)
  - [Overview](#overview)
  - [Domain: Task Management](#domain-task-management)
  - [Application flow (user → system)](#application-flow-user--system)
  - [Clean Architecture layers](#clean-architecture-layers)
  - [Backend use case flow](#backend-use-case-flow)
  - [Data flow](#data-flow)
  - [GCP integration map](#gcp-integration-map)
  - [Diagram — Clean Architecture dependency rule](#diagram--clean-architecture-dependency-rule)
  - [Diagram — Backend request sequence (CRUD)](#diagram--backend-request-sequence-crud)
  - [Diagram — Pub/Sub event flow](#diagram--pubsub-event-flow)
  - [Diagram — GCP deployment topology](#diagram--gcp-deployment-topology)
  - [Backend tech stack](#backend-tech-stack)
  - [Frontend tech stack](#frontend-tech-stack)
  - [Infrastructure / DevOps tech stack](#infrastructure--devops-tech-stack)
  - [Why Go + Gin](#why-go--gin)
  - [Why Cloud SQL (PostgreSQL)](#why-cloud-sql-postgresql)
  - [Why Pub/Sub](#why-pubsub)
  - [Trade-off: Gin vs Fiber](#trade-off-gin-vs-fiber)
  - [Trade-off: GORM vs sqlx vs pgx](#trade-off-gorm-vs-sqlx-vs-pgx)
  - [Trade-off: Next.js vs Vite React](#trade-off-nextjs-vs-vite-react)
  - [Backend folder layout (Strict Clean Architecture)](#backend-folder-layout-strict-clean-architecture)
  - [Frontend folder layout](#frontend-folder-layout)
  - [Infrastructure folder layout](#infrastructure-folder-layout)
  - [Database schema](#database-schema)
  - [Database optimization examples](#database-optimization-examples)
  - [JWT authentication flow](#jwt-authentication-flow)
  - [Frontend and backend communication](#frontend-and-backend-communication)

## Overview

The system is a **Task Management API** demonstrating production-grade patterns for a GCP-native full-stack application:

- **Backend API** (Go + Gin) with strict Clean Architecture — domain entities are independent of frameworks, databases, and GCP SDKs
- **Database** — GCP Cloud SQL (PostgreSQL) with query optimization, proper indexing, and pagination
- **Messaging** — GCP Pub/Sub for event-driven processing (task status changes publish events; a subscriber processes them asynchronously)
- **Auth** — JWT-based authentication with registration and login
- **Frontend** — React SPA (Vite) that connects to the API and triggers Pub/Sub events
- **Infrastructure** — Terraform for Cloud Run, Cloud SQL, Pub/Sub; GitHub Actions CI/CD

## Domain: Task Management

A focused domain that demonstrates all required integrations naturally:

| Entity | Purpose |
|--------|---------|
| **User** | Registration, login, JWT token issuance |
| **Task** | CRUD operations — title, description, status, priority, assignee |
| **TaskEvent** | Published to Pub/Sub when task status changes (created, updated, completed) |

This domain is complex enough to show Clean Architecture separation but simple enough for a POC.

## Application flow (user → system)

1. User opens the React app → Login or Register page
2. **Register:** `POST /api/v1/auth/register` → server creates user, returns JWT
3. **Login:** `POST /api/v1/auth/login` → server validates credentials, returns JWT
4. Authenticated user sees Task Dashboard → `GET /api/v1/tasks` (with JWT in `Authorization` header)
5. **Create task:** `POST /api/v1/tasks` → server persists to Cloud SQL → publishes `task.created` event to Pub/Sub
6. **Update task status:** `PATCH /api/v1/tasks/:id/status` → server updates DB → publishes `task.status_changed` event
7. **Pub/Sub subscriber** (separate goroutine or Cloud Run service) receives events → processes (log, notify, analytics)
8. **Trigger Pub/Sub demo:** UI button calls `POST /api/v1/events/publish` → publishes a test message → subscriber logs it

## Clean Architecture layers

Strict layer separation — **dependencies point inward only** (Dependency Rule):

| Layer | Package | Responsibility | Depends on |
|-------|---------|---------------|------------|
| **Domain** | `internal/domain` | Entities (`User`, `Task`), value objects, domain errors | Nothing (pure Go) |
| **Use Case** | `internal/usecase` | Business rules, port interfaces (repository + publisher), DTOs | Domain only |
| **Repository** | `internal/repository` | Data access — PostgreSQL via GORM | Domain, Use Case ports |
| **Delivery** | `internal/delivery/http` | Gin handlers, middleware (JWT, CORS, logging) | Use Case only |
| **Infrastructure** | `internal/infrastructure` | GCP Pub/Sub client, JWT service, config | Domain, Use Case ports |

**Key principle:** Use Case defines **port interfaces** (`TaskRepository`, `EventPublisher`). Repository and Infrastructure implement them. Delivery calls Use Case only. Domain knows nothing about the outside world.

## Backend use case flow

| Step | Owner | What happens |
|------|-------|-------------|
| HTTP | `delivery/http` handler | Accept request, bind JSON, validate, HTTP status |
| Auth | `infrastructure/auth` middleware | Extract JWT from `Authorization: Bearer <token>`, validate, inject `userID` into context |
| Business rules | `usecase` | `CreateTask`: validate → persist via `TaskRepository` → publish event via `EventPublisher` |
| | | `UpdateTaskStatus`: load task → authorize (owner check) → update → publish `task.status_changed` |
| | | `GetTasks`: load from repository with pagination + filtering |
| Data | `repository` (GORM + PostgreSQL) | SQL queries with proper indexing, `LIMIT`/`OFFSET` pagination |
| Events | `infrastructure/pubsub` | Publish JSON messages to GCP Pub/Sub topic |

## Data flow

**Authentication (Register + Login)**

- **Register:** Handler → Use Case validates + hashes password (bcrypt) → Repository `INSERT users` → Use Case generates JWT → Handler returns `{ token }`
- **Login:** Handler → Use Case loads user by email → compare hash → generate JWT → Handler returns `{ token }`

**Task CRUD**

- **Create:** Handler (JWT verified) → Use Case builds entity → Repository `INSERT tasks` → **Pub/Sub publish** `task.created` → Handler returns task DTO
- **List:** Handler → Use Case → Repository `SELECT tasks WHERE user_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?` → Use Case maps to DTOs → Handler returns paginated JSON
- **Update status:** Handler → Use Case loads + authorizes → Repository `UPDATE tasks SET status = ?` → **Pub/Sub publish** `task.status_changed` → Handler returns updated DTO

**Pub/Sub event processing**

- Publisher serializes event to JSON → sends to GCP Pub/Sub topic `task-events`
- Subscriber pulls from subscription `task-events-sub` → deserializes → processes (log, webhook, etc.) → `Ack`

## GCP integration map

| GCP Service | Usage | Connection |
|------------|-------|------------|
| **Cloud SQL (PostgreSQL)** | Primary database — users, tasks | Cloud SQL Auth Proxy or private IP in VPC |
| **Pub/Sub** | Async event processing — task lifecycle events | Go client `cloud.google.com/go/pubsub` |
| **Cloud Run** | Container hosting — backend API + subscriber | Docker image from GitHub Actions CI/CD |
| **Artifact Registry** | Docker image storage | Push from CI, pull by Cloud Run |
| **Secret Manager** | DB password, JWT secret, assembled `DATABASE_URL` | Cloud Run `env.value_source.secret_key_ref` + `secretAccessor` on the API service account |
| **Cloud IAM** | Service account permissions | Least-privilege for each service |

## Diagram — Clean Architecture dependency rule

```mermaid
flowchart TB
  subgraph Domain ["Domain (innermost)"]
    E[Entities: User, Task]
    VO[Value Objects: TaskStatus, Priority]
    DE[Domain Errors]
  end
  subgraph UseCase ["Use Case"]
    UC[Business Logic]
    PI[Port Interfaces]
    DTO[DTOs]
  end
  subgraph Adapters ["Adapters (outer)"]
    REPO[Repository — GORM/PostgreSQL]
    HTTP[Delivery — Gin Handlers]
    PS[Infrastructure — Pub/Sub]
    AUTH[Infrastructure — JWT]
  end

  HTTP --> UC
  UC --> PI
  REPO -.implements.-> PI
  PS -.implements.-> PI
  AUTH -.implements.-> PI
  UC --> E
  UC --> VO
  UC --> DE
  REPO --> E
```

## Diagram — Backend request sequence (CRUD)

```mermaid
sequenceDiagram
  participant C as React Client
  participant MW as JWT Middleware
  participant H as Gin Handler
  participant U as UseCase
  participant R as Repository
  participant DB as Cloud SQL (PostgreSQL)
  participant PS as Pub/Sub

  C->>MW: POST /api/v1/tasks (Bearer token)
  MW->>MW: Validate JWT
  MW->>H: Inject userID to context
  H->>U: CreateTask(userID, dto)
  U->>U: Validate + build entity
  U->>R: Save(task)
  R->>DB: INSERT INTO tasks ...
  DB-->>R: OK
  R-->>U: task
  U->>PS: Publish("task.created", event)
  PS-->>U: OK
  U-->>H: TaskResponseDTO
  H-->>C: 201 JSON

  C->>MW: GET /api/v1/tasks?page=1&limit=10
  MW->>H: Inject userID
  H->>U: GetTasks(userID, pagination)
  U->>R: FindByUserID(userID, limit, offset)
  R->>DB: SELECT ... WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
  DB-->>R: rows
  R-->>U: []Task, totalCount
  U-->>H: PaginatedResponse[TaskDTO]
  H-->>C: 200 JSON
```

## Diagram — Pub/Sub event flow

```mermaid
sequenceDiagram
  participant API as Backend API
  participant T as Pub/Sub Topic (task-events)
  participant S as Subscription (task-events-sub)
  participant W as Subscriber Worker

  API->>T: Publish JSON {event_type, task_id, ...}
  T->>S: Deliver message
  S->>W: Pull / Push message
  W->>W: Process event (log, notify, analytics)
  W->>S: Ack
```

## Diagram — GCP deployment topology

```mermaid
flowchart LR
  subgraph GitHub
    GHA[GitHub Actions]
  end
  subgraph GCP ["Google Cloud Platform"]
    AR[Artifact Registry]
    CR_API[Cloud Run — API]
    CR_SUB[Cloud Run — Subscriber]
    CSQL[Cloud SQL — PostgreSQL]
    PSTOPIC[Pub/Sub Topic]
    PSSUB[Pub/Sub Subscription]
    SM[Secret Manager]
    IAM[Cloud IAM]
  end
  subgraph Client
    FE[React SPA — CDN/Bucket]
  end

  GHA -->|docker push| AR
  AR -->|deploy| CR_API
  AR -->|deploy| CR_SUB
  CR_API -->|SQL| CSQL
  CR_API -->|publish| PSTOPIC
  PSTOPIC --> PSSUB
  PSSUB -->|push/pull| CR_SUB
  SM -.->|secrets| CR_API
  SM -.->|secrets| CR_SUB
  IAM -.->|permissions| CR_API
  IAM -.->|permissions| CR_SUB
  FE -->|HTTPS| CR_API
```

## Backend tech stack

| Technology | Role |
|-----------|--------|
| **Go 1.23+** | Language and runtime |
| **Gin** | HTTP router / middleware |
| **GORM** | ORM for PostgreSQL (with raw SQL escape hatch for optimized queries) |
| **GCP Pub/Sub SDK** | `cloud.google.com/go/pubsub` — publish and subscribe |
| **golang-jwt/jwt** | JWT token generation and validation |
| **golang-migrate** | Database migrations (versioned SQL files) |
| **bcrypt** | Password hashing |
| **godotenv** | Optional `.env` for local development |
| **testify** | `assert` + `mock` for unit tests |
| **validator** | Struct validation for request DTOs |

## Frontend tech stack

| Technology | Role |
|-----------|--------|
| **React 19** | UI framework — functional components + hooks |
| **Vite** | Build and dev server |
| **TypeScript** | Type safety |
| **Tailwind CSS** | Utility-first styling |
| **React Router** | Client-side routing |
| **Axios** or **fetch** | HTTP client to backend API |

## Infrastructure / DevOps tech stack

| Technology | Role |
|-----------|--------|
| **Terraform** | IaC — provision Cloud Run, Cloud SQL, Pub/Sub, IAM, Secret Manager |
| **Docker** | Multi-stage build for Go binary |
| **GitHub Actions** | CI/CD — test, build, push image, deploy to Cloud Run |
| **Cloud SQL Auth Proxy** | Secure local connection to Cloud SQL during development |

## Why Go + Gin

- **Go** — fast compilation, single binary deploy, built-in concurrency (goroutines for Pub/Sub subscriber), strong standard library
- **Gin** — most popular Go web framework, excellent middleware ecosystem, familiar to most Go developers, battle-tested in production
- **Clean Architecture** fits Go naturally — interfaces for ports, structs for entities, no inheritance complexity

## Why Cloud SQL (PostgreSQL)

- **Managed** — automatic backups, patching, HA replicas handled by GCP
- **PostgreSQL** — rich feature set (JSONB, full-text search, CTEs, window functions) for demonstrating query optimization
- **Cloud SQL Auth Proxy** — IAM-based auth, no passwords in connection strings for production
- **Familiar** — most teams know PostgreSQL; easy migration path from local dev to Cloud SQL

## Why Pub/Sub

- **Fully managed** — no broker to maintain (vs self-hosted RabbitMQ/Kafka)
- **At-least-once delivery** — reliable for task events
- **Push and pull** — flexible subscriber patterns (Cloud Run push endpoint or pull from a worker)
- **Scales to zero** — Cloud Run subscriber only runs when messages arrive (cost-efficient for POC)
- **Native GCP integration** — IAM permissions, logging, monitoring built in

## Trade-off: Gin vs Fiber

| Criterion | Gin | Fiber |
|-----------|-----|-------|
| Ecosystem maturity | Very mature, largest community | Growing, younger |
| API style | `net/http` compatible | Express.js-like (fasthttp) |
| Middleware | Rich ecosystem | Rich, Express-inspired |
| `net/http` compatibility | Full — easy to integrate any Go library | fasthttp-based — some `net/http` middleware needs wrapping |
| Performance | Fast enough for almost all workloads | Slightly faster raw throughput (fasthttp) |
| **Decision** | **Gin** — wider adoption, full `net/http` compat, safer for GCP SDK integration | — |

Gin is chosen because GCP client libraries and most Go ecosystem tools assume `net/http`. Fiber's fasthttp foundation occasionally causes friction with middleware that expects `http.Request`.

## Trade-off: GORM vs sqlx vs pgx

| Criterion | GORM | sqlx | pgx |
|-----------|------|------|-----|
| Abstraction | Full ORM — migrations, relations, hooks | Thin — struct scanning on raw SQL | Driver-level — maximum control |
| Learning curve | Low for simple CRUD | Medium | Higher |
| Query optimization | Can drop to raw SQL via `db.Raw()` | Native SQL | Native SQL |
| Migrations | Built-in `AutoMigrate` or pair with golang-migrate | External tool needed | External tool needed |
| **Decision** | **GORM** for rapid CRUD + `db.Raw()` for optimized queries | — | — |

For a POC, GORM accelerates development. Performance-critical queries use `db.Raw()` or `db.Exec()` to hand-write SQL with proper indexes — demonstrating awareness of ORM limitations.

## Trade-off: Next.js vs Vite React

| Criterion | Next.js | Vite + React |
|-----------|---------|-------------|
| SSR / SSG | Built-in | SPA only (no SSR without extra config) |
| Complexity | Higher — file-based routing, server components, API routes | Minimal — standard React SPA |
| Deploy | Needs Node runtime or Vercel | Static files — any CDN or bucket |
| Fit for this POC | Overkill — backend is Go, no need for Node server | **Simple, fast, static deploy to GCS bucket** |
| **Decision** | — | **Vite + React** — lighter, frontend is thin client for Go API |

## Backend folder layout (Strict Clean Architecture)

```
backend/
├── cmd/
│   └── api/
│       └── main.go                    # Entry: config, DI, Gin, graceful shutdown
├── internal/
│   ├── config/
│   │   └── config.go                  # Env / .env loading (DB, JWT, GCP, ports)
│   ├── domain/
│   │   ├── user.go                    # User entity
│   │   ├── task.go                    # Task entity + TaskStatus enum
│   │   └── errors.go                  # Domain-level errors
│   ├── usecase/
│   │   ├── auth_usecase.go            # Register, Login (ports: UserRepository, JWTService)
│   │   ├── task_usecase.go            # CRUD + publish events (ports: TaskRepository, EventPublisher)
│   │   ├── ports.go                   # Interfaces: UserRepository, TaskRepository, EventPublisher, JWTService
│   │   └── dto.go                     # Request/Response DTOs
│   ├── repository/
│   │   ├── postgres_user.go           # GORM UserRepository implementation
│   │   ├── postgres_task.go           # GORM TaskRepository implementation (optimized queries)
│   │   └── postgres.go                # Connection setup (Cloud SQL / local)
│   ├── delivery/
│   │   └── http/
│   │       ├── handler/
│   │       │   ├── auth_handler.go    # Register, Login endpoints
│   │       │   └── task_handler.go    # CRUD + publish endpoints
│   │       ├── middleware/
│   │       │   ├── jwt.go             # JWT auth middleware
│   │       │   └── cors.go            # CORS middleware
│   │       └── router.go              # Route registration
│   └── infrastructure/
│       ├── auth/
│       │   └── jwt_service.go         # JWT generation + validation (implements JWTService port)
│       └── pubsub/
│           ├── publisher.go           # GCP Pub/Sub publisher (implements EventPublisher port)
│           └── subscriber.go          # GCP Pub/Sub subscriber (pull-based worker)
├── migrations/
│   ├── 000001_create_users.up.sql
│   ├── 000001_create_users.down.sql
│   ├── 000002_create_tasks.up.sql
│   └── 000002_create_tasks.down.sql
├── pkg/
│   ├── response/
│   │   └── json.go                    # Standard JSON response helpers
│   └── logger/
│       └── logger.go                  # Structured logging (slog or zerolog)
├── Dockerfile                         # Multi-stage optimized build
├── go.mod
└── go.sum
```

**Layer rules:**
- `domain/` — zero imports from other internal packages
- `usecase/` — imports only `domain/`; defines port interfaces
- `repository/` — imports `domain/` and implements `usecase/` port interfaces
- `delivery/http/` — imports `usecase/` only (calls use case methods, never repository directly)
- `infrastructure/` — imports `domain/` and implements `usecase/` port interfaces

## Frontend folder layout

```
frontend/
├── src/
│   ├── components/
│   │   ├── TaskCard.tsx               # Single task display
│   │   ├── TaskForm.tsx               # Create/edit task form
│   │   ├── TaskList.tsx               # Task list with pagination
│   │   └── PubSubDemo.tsx             # Button to trigger Pub/Sub test message
│   ├── pages/
│   │   ├── LoginPage.tsx
│   │   ├── RegisterPage.tsx
│   │   └── DashboardPage.tsx          # Task dashboard (main page)
│   ├── hooks/
│   │   ├── useAuth.ts                 # JWT token management
│   │   └── useTasks.ts                # Task API calls
│   ├── services/
│   │   └── api.ts                     # Axios/fetch client + interceptors (JWT header)
│   ├── types/
│   │   └── index.ts                   # TypeScript types matching backend DTOs
│   ├── App.tsx
│   ├── main.tsx
│   └── index.css                      # Tailwind imports
├── public/
├── package.json
├── tsconfig.json
├── vite.config.ts
├── tailwind.config.js
└── Dockerfile                         # Nginx static serve (production)
```

## Infrastructure folder layout

```
terraform/
├── main.tf                            # Provider, Cloud Run, Cloud SQL, Pub/Sub
├── variables.tf                       # Input variables (project_id, region, etc.)
├── outputs.tf                         # Cloud Run URL, Cloud SQL connection
├── terraform.tfvars.example           # Template for actual values
├── cloud_run.tf                       # Cloud Run service + IAM
├── cloud_sql.tf                       # Cloud SQL instance + database + user
├── pubsub.tf                          # Topic + subscription
├── iam.tf                             # Service accounts, Cloud SQL / Pub/Sub roles, Secret Manager accessor
└── secret_manager.tf                  # Secrets: DB password, JWT, Cloud SQL DATABASE_URL string

.github/
└── workflows/
    └── deploy.yml                     # CI: test → build → push → deploy to Cloud Run
```

## Database schema

```sql
-- users
CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       VARCHAR(255) UNIQUE NOT NULL,
    password    VARCHAR(255) NOT NULL,          -- bcrypt hash
    name        VARCHAR(255) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- tasks
CREATE TABLE tasks (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(500) NOT NULL,
    description TEXT,
    status      VARCHAR(50) NOT NULL DEFAULT 'todo',  -- todo | in_progress | done
    priority    VARCHAR(20) NOT NULL DEFAULT 'medium', -- low | medium | high | urgent
    due_date    TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

## Database optimization examples

Demonstrates awareness of query performance and PostgreSQL features:

**1. Composite index for user task listing (most frequent query)**
```sql
CREATE INDEX idx_tasks_user_status_created
    ON tasks (user_id, status, created_at DESC);
```
Covers `WHERE user_id = ? AND status = ? ORDER BY created_at DESC LIMIT ? OFFSET ?` without a table scan.

**2. Partial index for active tasks only**
```sql
CREATE INDEX idx_tasks_active
    ON tasks (user_id, created_at DESC)
    WHERE status != 'done';
```
Smaller index — skips completed tasks for the common "show my active tasks" query.

**3. Cursor-based pagination (vs OFFSET)**

For large datasets, `OFFSET` degrades — cursor-based pagination using `created_at` + `id` is O(1):
```sql
SELECT * FROM tasks
WHERE user_id = $1
  AND (created_at, id) < ($2, $3)
ORDER BY created_at DESC, id DESC
LIMIT $4;
```

**4. Task count by status (dashboard summary)**
```sql
SELECT status, COUNT(*) AS count
FROM tasks
WHERE user_id = $1
GROUP BY status;
```
Covered by `idx_tasks_user_status_created` index.

## JWT authentication flow

```mermaid
sequenceDiagram
  participant C as React Client
  participant H as Gin Handler
  participant U as AuthUseCase
  participant R as UserRepository
  participant J as JWTService
  participant DB as PostgreSQL

  Note over C,DB: Registration
  C->>H: POST /api/v1/auth/register {email, password, name}
  H->>U: Register(dto)
  U->>U: Validate + bcrypt hash password
  U->>R: Create(user)
  R->>DB: INSERT INTO users
  U->>J: GenerateToken(userID)
  J-->>U: JWT string
  U-->>H: {token, user}
  H-->>C: 201 JSON

  Note over C,DB: Login
  C->>H: POST /api/v1/auth/login {email, password}
  H->>U: Login(email, password)
  U->>R: FindByEmail(email)
  R->>DB: SELECT ... WHERE email = $1
  U->>U: bcrypt.CompareHashAndPassword
  U->>J: GenerateToken(userID)
  J-->>U: JWT string
  U-->>H: {token, user}
  H-->>C: 200 JSON

  Note over C,DB: Authenticated request
  C->>H: GET /api/v1/tasks (Authorization: Bearer <token>)
  H->>J: ValidateToken(token)
  J-->>H: userID (from claims)
  H->>U: GetTasks(userID, pagination)
```

## Frontend and backend communication

- **Dev:** Vite proxy `/api` → `http://localhost:8080` (same pattern as most SPA setups)
- **Auth:** JWT stored in memory (or `httpOnly` cookie for production); sent as `Authorization: Bearer <token>` header
- **Production:** React build to static files → GCS bucket or Cloud Run; API on Cloud Run with custom domain or same origin behind load balancer
- **CORS:** Backend allows configured origins; stricter in production

API details and JSON examples: [api.md](./api.md)
