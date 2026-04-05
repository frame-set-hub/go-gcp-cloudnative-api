# API Reference (Backend)

Single **canonical** reference for endpoints and example request/response — update here when the API changes.

Base URL (dev): `http://localhost:8080`

## Table of contents

- [API Reference (Backend)](#api-reference-backend)
  - [Table of contents](#table-of-contents)
  - [Endpoint summary](#endpoint-summary)
  - [Authentication](#authentication)
  - [POST /api/v1/auth/register](#post-apiv1authregister)
  - [POST /api/v1/auth/login](#post-apiv1authlogin)
  - [GET /api/v1/tasks](#get-apiv1tasks)
  - [POST /api/v1/tasks](#post-apiv1tasks)
  - [GET /api/v1/tasks/:id](#get-apiv1tasksid)
  - [PATCH /api/v1/tasks/:id/status](#patch-apiv1tasksidstatus)
  - [DELETE /api/v1/tasks/:id](#delete-apiv1tasksid)
  - [POST /api/v1/events/publish](#post-apiv1eventspublish)
  - [Standard error format](#standard-error-format)
  - [Pagination format](#pagination-format)

## Endpoint summary

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `POST` | `/api/v1/auth/register` | No | Create account → return JWT |
| `POST` | `/api/v1/auth/login` | No | Authenticate → return JWT |
| `GET` | `/api/v1/tasks` | JWT | List tasks (paginated, filterable) |
| `POST` | `/api/v1/tasks` | JWT | Create task → publish `task.created` event |
| `GET` | `/api/v1/tasks/:id` | JWT | Get single task |
| `PATCH` | `/api/v1/tasks/:id/status` | JWT | Update task status → publish `task.status_changed` event |
| `DELETE` | `/api/v1/tasks/:id` | JWT | Delete task |
| `POST` | `/api/v1/events/publish` | JWT | Publish a test message to Pub/Sub (demo endpoint) |

## Authentication

All endpoints except `/auth/*` require a JWT token in the `Authorization` header:

```
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

Token payload (claims):

```json
{
  "sub": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "exp": 1700000000,
  "iat": 1699996400
}
```

- `sub` — user UUID
- `exp` — expiration (default 24h for POC; 15min for production)

## POST `/api/v1/auth/register`

**Request body (JSON)**

```json
{
  "email": "john@example.com",
  "password": "securePassword123",
  "name": "John Doe"
}
```

**Success response — `201 Created`**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "john@example.com",
    "name": "John Doe",
    "createdAt": "2025-04-05T10:00:00Z"
  }
}
```

**Errors**

| HTTP | When |
|------|------|
| `400` | Validation failed (missing fields, email format, password too short) |
| `409` | Email already registered |

## POST `/api/v1/auth/login`

**Request body (JSON)**

```json
{
  "email": "john@example.com",
  "password": "securePassword123"
}
```

**Success response — `200 OK`**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "john@example.com",
    "name": "John Doe",
    "createdAt": "2025-04-05T10:00:00Z"
  }
}
```

**Errors**

| HTTP | When |
|------|------|
| `400` | Missing email or password |
| `401` | Invalid email or password |

## GET `/api/v1/tasks`

**Query parameters**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `page` | int | `1` | Page number (1-indexed) |
| `limit` | int | `20` | Items per page (max 100) |
| `status` | string | — | Filter by status: `todo`, `in_progress`, `done` |
| `priority` | string | — | Filter by priority: `low`, `medium`, `high`, `urgent` |
| `sort` | string | `created_at` | Sort field: `created_at`, `due_date`, `priority` |
| `order` | string | `desc` | Sort order: `asc`, `desc` |
| `cursor` | string | — | Opaque cursor for **keyset pagination** (see `pagination.nextCursor`). Only applied when `sort=created_at`. Format: `{uuid}\|{RFC3339Nano}` |

**Example:** `GET /api/v1/tasks?page=1&limit=10&status=todo&sort=created_at&order=desc`

**Cursor example:** `GET /api/v1/tasks?limit=10&sort=created_at&order=desc&cursor=<nextCursor>`

**Success response — `200 OK`**

```json
{
  "data": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "title": "Implement user auth",
      "description": "Add JWT-based authentication",
      "status": "in_progress",
      "priority": "high",
      "dueDate": "2025-04-10T00:00:00Z",
      "createdAt": "2025-04-05T10:00:00Z",
      "updatedAt": "2025-04-05T12:30:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 42,
    "totalPages": 5,
    "nextCursor": "660e8400-e29b-41d4-a716-446655440099|2025-04-05T12:30:00.123456789Z"
  }
}
```

`nextCursor` is omitted when there is no following page. It is present when more tasks exist for the current filter and `sort=created_at` (both offset and cursor modes).

## POST `/api/v1/tasks`

**Request body (JSON)**

```json
{
  "title": "Implement user auth",
  "description": "Add JWT-based authentication to all protected endpoints",
  "priority": "high",
  "dueDate": "2025-04-10T00:00:00Z"
}
```

- `title` — required (max 500 chars)
- `description` — optional
- `priority` — optional, default `medium` (`low`, `medium`, `high`, `urgent`)
- `dueDate` — optional, ISO 8601

**Success response — `201 Created`**

```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "title": "Implement user auth",
  "description": "Add JWT-based authentication to all protected endpoints",
  "status": "todo",
  "priority": "high",
  "dueDate": "2025-04-10T00:00:00Z",
  "createdAt": "2025-04-05T10:00:00Z",
  "updatedAt": "2025-04-05T10:00:00Z"
}
```

**Side effect:** Publishes `task.created` event to Pub/Sub topic `task-events`.

**Errors**

| HTTP | When |
|------|------|
| `400` | Title missing or too long |
| `401` | No or invalid JWT |

## GET `/api/v1/tasks/:id`

**Success response — `200 OK`** — same shape as single task in list response.

**Errors**

| HTTP | When |
|------|------|
| `401` | No or invalid JWT |
| `403` | Task belongs to another user |
| `404` | Task not found |

## PATCH `/api/v1/tasks/:id/status`

**Request body (JSON)**

```json
{
  "status": "done"
}
```

- Valid transitions: `todo` → `in_progress` → `done` (or any direct — POC does not enforce strict FSM)

**Success response — `200 OK`** — returns updated task.

**Side effect:** Publishes `task.status_changed` event to Pub/Sub topic `task-events`.

**Errors**

| HTTP | When |
|------|------|
| `400` | Invalid status value |
| `401` | No or invalid JWT |
| `403` | Task belongs to another user |
| `404` | Task not found |

## DELETE `/api/v1/tasks/:id`

**Success response — `204 No Content`**

**Errors**

| HTTP | When |
|------|------|
| `401` | No or invalid JWT |
| `403` | Task belongs to another user |
| `404` | Task not found |

## POST `/api/v1/events/publish`

Demo endpoint — publishes a test message to Pub/Sub and returns the result.

**Request body (JSON)**

```json
{
  "message": "Hello from the frontend!"
}
```

**Success response — `200 OK`**

```json
{
  "status": "published",
  "messageId": "1234567890",
  "topic": "task-events"
}
```

**Errors**

| HTTP | When |
|------|------|
| `401` | No or invalid JWT |
| `500` | Pub/Sub publish failed |

## Standard error format

All errors return JSON with a consistent shape:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Title is required"
  }
}
```

| Field | Description |
|-------|-------------|
| `code` | Machine-readable error code (e.g. `VALIDATION_ERROR`, `UNAUTHORIZED`, `NOT_FOUND`, `CONFLICT`, `INTERNAL_ERROR`) |
| `message` | Human-readable description |

## Pagination format

All list endpoints use the same pagination wrapper:

```json
{
  "data": [ ... ],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 42,
    "totalPages": 3,
    "nextCursor": "…"
  }
}
```

`nextCursor` may be absent when there is no next page.

Processing flow: [architech.md](./architech.md)
