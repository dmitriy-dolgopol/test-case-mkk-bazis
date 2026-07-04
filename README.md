# Task Management Service

REST API сервис управления задачами в командах: ролевая модель (owner/admin/member),
история изменений задач, комментарии, аналитика на сложных SQL-запросах,
кеширование в Redis, rate limiting, circuit breaker и Prometheus-метрики.

## Стек

- Go 1.25, `chi` (роутер), `sqlx` + `go-sql-driver/mysql`
- MySQL 8 (хранение данных), Redis 7 (кеш + rate limiting)
- `golang-migrate` (миграции, встроены в бинарник через `embed`)
- `golang-jwt` + `bcrypt` (аутентификация)
- `sony/gobreaker` (circuit breaker для мок email-сервиса)
- `prometheus/client_golang` (метрики)
- `testify` + `testcontainers-go` (тесты)
- Docker / Docker Compose

## Быстрый старт (Docker Compose)

```bash
make docker-up
# либо: docker compose up --build -d
```

Сервис поднимется на `http://localhost:8080`, MySQL — на `:3306`, Redis — на `:6379`.
Миграции применяются автоматически при старте приложения.

Остановить и удалить volume с данными:

```bash
make docker-down
```

## Локальный запуск без Docker

1. Поднять MySQL и Redis (например, через `docker compose up mysql redis -d`).
2. Скопировать `.env.example` в `.env` или отредактировать `config.yaml` под свою среду.
3. Запустить сервис:

```bash
go run ./cmd/api
# или: make run
```

Флаг `-config` позволяет указать путь к конфигу: `go run ./cmd/api -config ./config.yaml`.

## Конфигурация

Настройки читаются из `config.yaml`, могут быть переопределены переменными окружения
с префиксом `APP_` (см. `.env.example`), например `APP_DATABASE_HOST`, `APP_JWT_SECRET`.

## Тестирование

```bash
make test              # unit-тесты бизнес-логики (internal/service), с покрытием
make test-cover        # unit-тесты + подробный отчёт покрытия по функциям
make test-integration  # интеграционные тесты (требуют запущенный Docker)
```

Unit-тесты покрывают бизнес-логику сервисного слоя (роли, валидация, кеш, история
изменений) на моках репозиториев — покрытие пакета `internal/service` ≥85%.

Интеграционные тесты поднимают реальный MySQL через `testcontainers-go`, прогоняют
миграции и проверяют репозитории, включая три обязательных сложных SQL-запроса.

## API

Базовый префикс: `/api/v1`. Аутентифицированные эндпоинты требуют заголовок
`Authorization: Bearer <token>`, полученный из `/login`.

### Аутентификация

- `POST /api/v1/register` — регистрация (`email`, `password`, `name`)
- `POST /api/v1/login` — вход, возвращает JWT

### Команды

- `POST /api/v1/teams` — создать команду (создатель становится `owner`)
- `GET /api/v1/teams` — команды текущего пользователя
- `POST /api/v1/teams/{id}/invite` — пригласить пользователя по email (только `owner`/`admin`);
  отправка уведомления идёт через мок email-сервиса, защищённый circuit breaker'ом —
  при недоступности сервиса приглашение всё равно фиксируется (`email_sent: false`)

### Задачи

- `POST /api/v1/tasks` — создать задачу (только член команды)
- `GET /api/v1/tasks?team_id=1&status=todo&assignee_id=5&page=1&page_size=20` — список с
  фильтрацией и пагинацией (результат кешируется в Redis на 5 минут)
- `PUT /api/v1/tasks/{id}` — обновить задачу (owner/admin — любую в команде, member —
  только созданную или назначенную на себя); каждое изменение фиксируется в `task_history`
- `GET /api/v1/tasks/{id}/history` — история изменений задачи

### Комментарии

- `POST /api/v1/tasks/{id}/comments` — добавить комментарий
- `GET /api/v1/tasks/{id}/comments` — список комментариев

### Аналитика (сложные SQL-запросы)

- `GET /api/v1/teams/stats` — для каждой команды: название, количество участников,
  количество задач в статусе `done` за последние 7 дней (JOIN 3+ таблиц + агрегация)
- `GET /api/v1/teams/top-creators?month=YYYY-MM&team_id=1` — топ-3 пользователя по
  количеству созданных задач в команде за месяц (оконная функция `ROW_NUMBER()`)
- `GET /api/v1/tasks/integrity-issues` — задачи, где assignee не является членом
  команды этой задачи (проверка целостности связанных таблиц)

### Инфраструктура

- `GET /health` — проверка живости
- `GET /metrics` — метрики Prometheus (`http_requests_total`, `http_errors_total`,
  `http_request_duration_seconds`)

## Архитектура

```
cmd/api            — точка входа, сборка зависимостей, graceful shutdown
internal/config     — конфигурация (viper: YAML + ENV)
internal/db         — подключения MySQL/Redis, применение миграций
internal/domain     — модели предметной области
internal/repository — SQL-запросы, включая аналитические
internal/service    — бизнес-логика и проверки прав доступа
internal/handler    — HTTP-хендлеры и роутер (chi)
internal/middleware — JWT-auth, rate limiting, Prometheus-метрики, recover
internal/cache      — Redis-кеш списков задач
internal/circuitbreaker — обёртка gobreaker для внешнего email-сервиса
internal/emailmock  — мок внешнего email-сервиса
internal/metrics    — Prometheus-коллекторы
migrations          — SQL-миграции (embed) под golang-migrate
tests/integration   — интеграционные тесты (testcontainers-go)
```

### Схема данных

```
users ← teams.created_by
users ← team_members.user_id, teams ← team_members.team_id      (роли: owner/admin/member)
users ← tasks.assignee_id, teams ← tasks.team_id, users ← tasks.created_by
tasks ← task_history.task_id, users ← task_history.changed_by
tasks ← task_comments.task_id, users ← task_comments.user_id
```

Индексы: `users(email)` unique; `team_members(team_id, user_id)` unique +
`team_members(user_id)`; `tasks(team_id, status)`, `tasks(assignee_id)`,
`tasks(created_by, created_at)`, `tasks(team_id, status, updated_at)`;
`task_history(task_id)`; `task_comments(task_id)`.

## Оптимизации

- **Redis-кеш**: список задач команды кешируется на 5 минут (TTL настраивается в
  `config.yaml: cache.task_list_ttl_seconds`), инвалидируется при создании/обновлении задач.
- **Connection pooling**: `database.max_open_conns` / `max_idle_conns` /
  `conn_max_lifetime_minutes` в конфигурации.
- **Пагинация на уровне БД**: `LIMIT/OFFSET` в SQL-запросе списка задач.
- **Rate limiting**: 100 запросов/мин на пользователя (или IP для анонимных запросов),
  реализовано через `INCR`/`EXPIRE` в Redis.
- **Circuit breaker**: защищает вызов мок email-сервиса от каскадных задержек при
  приглашении в команду.
- **Graceful shutdown**: корректная остановка HTTP-сервера по `SIGINT`/`SIGTERM`.
