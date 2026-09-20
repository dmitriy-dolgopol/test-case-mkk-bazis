# Task Management Service

A REST API service for managing tasks in teams: role model (owner/admin/member),
task change history, comments, analytics based on complex SQL queries,
Redis caching, rate limiting, circuit breaker, and Prometheus metrics.

## Stack

- Go 1.25, `chi` (router), `sqlx` + `go-sql-driver/mysql`
- MySQL 8 (data storage), Redis 7 (cache + rate limiting)
- `golang-migrate` (migrations embedded into the binary via `embed`)
- `golang-jwt` + `bcrypt` (authentication)
- `sony/gobreaker` (circuit breaker for the mock email service)
- `prometheus/client_golang` (metrics)
- `testify` + `testcontainers-go` (tests)
- Docker / Docker Compose

## Quick Start (Docker Compose)

```bash
make docker-up
# or: docker compose up --build -d
```

The service will be available at `http://localhost:8080`, MySQL at `:3306`,
and Redis at `:6379`. Migrations are applied automatically when the application starts.

To stop the services and remove the data volume:

```bash
make docker-down
```

## Local Run Without Docker

1. Start MySQL and Redis, for example with `docker compose up mysql redis -d`.
2. Copy `.env.example` to `.env` or edit `config.yaml` for your environment.
3. Start the service:

```bash
go run ./cmd/api
# or: make run
```

The `-config` flag lets you specify a config path:
`go run ./cmd/api -config ./config.yaml`.

## Configuration

Settings are read from `config.yaml` and can be overridden with environment variables
using the `APP_` prefix, see `.env.example`, for example `APP_DATABASE_HOST`,
`APP_JWT_SECRET`.

## Testing

```bash
make test              # unit tests for business logic (internal/service), with coverage
make test-cover        # unit tests + detailed function-level coverage report
make test-integration  # integration tests (require Docker to be running)
```

Unit tests cover the business logic of the service layer (roles, validation, cache,
change history) using repository mocks. Coverage for the `internal/service` package is >=85%.

Integration tests start a real MySQL instance via `testcontainers-go`, run migrations,
and verify repositories, including the three required complex SQL queries.

## API

Base prefix: `/api/v1`. Authenticated endpoints require the
`Authorization: Bearer <token>` header, obtained from `/login`.

### Authentication

- `POST /api/v1/register` - registration (`email`, `password`, `name`)
- `POST /api/v1/login` - login, returns a JWT

### Teams

- `POST /api/v1/teams` - create a team (the creator becomes the `owner`)
- `GET /api/v1/teams` - teams of the current user
- `POST /api/v1/teams/{id}/invite` - invite a user by email (`owner`/`admin` only);
  notification is sent through a mock email service protected by a circuit breaker.
  If the service is unavailable, the invitation is still recorded (`email_sent: false`)

### Tasks

- `POST /api/v1/tasks` - create a task (team members only)
- `GET /api/v1/tasks?team_id=1&status=todo&assignee_id=5&page=1&page_size=20` - list tasks
  with filtering and pagination (the result is cached in Redis for 5 minutes)
- `PUT /api/v1/tasks/{id}` - update a task (owner/admin can update any task in the team;
  member can update only tasks they created or tasks assigned to them);
  every change is recorded in `task_history`
- `GET /api/v1/tasks/{id}/history` - task change history

### Comments

- `POST /api/v1/tasks/{id}/comments` - add a comment
- `GET /api/v1/tasks/{id}/comments` - list comments

### Analytics (Complex SQL Queries)

- `GET /api/v1/teams/stats` - for each team: name, number of members,
  number of tasks with the `done` status over the last 7 days
  (JOIN across 3+ tables + aggregation)
- `GET /api/v1/teams/top-creators?month=YYYY-MM&team_id=1` - top 3 users by
  number of tasks created in a team during a month (`ROW_NUMBER()` window function)
- `GET /api/v1/tasks/integrity-issues` - tasks where the assignee is not a member
  of the task's team (referential integrity check across related tables)

### Infrastructure

- `GET /health` - liveness check
- `GET /metrics` - Prometheus metrics (`http_requests_total`, `http_errors_total`,
  `http_request_duration_seconds`)

## Architecture

```text
cmd/api            - entry point, dependency assembly, graceful shutdown
internal/config     - configuration (viper: YAML + ENV)
internal/db         - MySQL/Redis connections, migration execution
internal/domain     - domain models
internal/repository - SQL queries, including analytical queries
internal/service    - business logic and access control checks
internal/handler    - HTTP handlers and router (chi)
internal/middleware - JWT auth, rate limiting, Prometheus metrics, recover
internal/cache      - Redis cache for task lists
internal/circuitbreaker - gobreaker wrapper for the external email service
internal/emailmock  - mock external email service
internal/metrics    - Prometheus collectors
migrations          - SQL migrations (embed) for golang-migrate
tests/integration   - integration tests (testcontainers-go)
```

### Data Schema

```text
users <- teams.created_by
users <- team_members.user_id, teams <- team_members.team_id      (roles: owner/admin/member)
users <- tasks.assignee_id, teams <- tasks.team_id, users <- tasks.created_by
tasks <- task_history.task_id, users <- task_history.changed_by
tasks <- task_comments.task_id, users <- task_comments.user_id
```

Indexes: `users(email)` unique; `team_members(team_id, user_id)` unique +
`team_members(user_id)`; `tasks(team_id, status)`, `tasks(assignee_id)`,
`tasks(created_by, created_at)`, `tasks(team_id, status, updated_at)`;
`task_history(task_id)`; `task_comments(task_id)`.

## Optimizations

- **Redis cache**: the team task list is cached for 5 minutes. The TTL is configurable in
  `config.yaml: cache.task_list_ttl_seconds` and is invalidated when tasks are created or updated.
- **Connection pooling**: `database.max_open_conns` / `max_idle_conns` /
  `conn_max_lifetime_minutes` in the configuration.
- **Database-level pagination**: `LIMIT/OFFSET` in the SQL query for the task list.
- **Rate limiting**: 100 requests/min per user, or per IP for anonymous requests,
  implemented via `INCR`/`EXPIRE` in Redis.
- **Circuit breaker**: protects calls to the mock email service from cascading delays
  during team invitations.
- **Graceful shutdown**: proper HTTP server shutdown on `SIGINT`/`SIGTERM`.
