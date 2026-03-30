# 📋 Task Management API

RESTful API + **Event-Driven Internal System** untuk manajemen task dan project, dibangun dengan **Go** menggunakan standard library `net/http`.

## ✨ Features

- **REST API** — CRUD untuk User, Project, Task
- **JWT Authentication** — Secure endpoints dengan HS256 token
- **Event-Driven Architecture** — Async event processing untuk task lifecycle
- **Background Worker Pool** — Configurable goroutine consumer pool
- **Retry Mechanism** — Exponential backoff dengan dead letter handler
- **Graceful Shutdown** — Server, event bus, dan worker shutdown dengan benar

## Tech Stack

- **Go 1.25** — Backend API
- **PostgreSQL** — Database
- **JWT (HS256)** — Authentication
- **bcrypt** — Password hashing

## Architecture

```
┌─────────────┐     ┌──────────────┐     ┌─────────────┐
│  HTTP Layer │     │   Service    │     │  Repository  │
│  (Handler)  │────▶│  (Business)  │────▶│ (Database)   │
└─────────────┘     └──────┬───────┘     └─────────────┘
                           │ publish
                    ┌──────▼───────┐
                    │   Event Bus  │  ← in-memory channel queue
                    │  (MemoryBus) │
                    └──────┬───────┘
                           │ consume
                    ┌──────▼───────┐
                    │    Worker    │  ← goroutine pool (N workers)
                    │    Pool      │
                    └──────┬───────┘
                           │ dispatch
               ┌───────────┼───────────┐
               ▼           ▼           ▼
          Log Handler  Notify Handler  ... (extensible)
```

## Project Structure

```
.
├── cmd/api/main.go                          # Entry point + dependency wiring
├── internal/
│   ├── config/                              # Database configuration
│   ├── handler/                             # HTTP handlers (controllers)
│   ├── middleware/                           # JWT auth, logger, recovery
│   ├── model/                               # Data models
│   ├── repository/                          # Database access layer
│   ├── response/                            # Standardized API response
│   ├── service/                             # Business logic + event publishing
│   ├── utils/                               # JWT token generation
│   └── event/                               # Event-driven system
│       ├── event.go                         # Event model, types, payloads
│       ├── bus.go                           # Bus interface (pure queue)
│       ├── memory_bus.go                    # In-memory channel implementation
│       ├── worker.go                        # Worker pool + retry + dispatch
│       ├── retry.go                         # RetryPolicy (exponential backoff)
│       ├── errors.go                        # Sentinel errors
│       └── handler/                         # Event handlers
│           ├── log_handler.go               # Audit trail logging
│           └── notification_handler.go      # Notification simulation
└── migrations/                              # SQL migration files
```

## Setup

### 1. Clone Repository

```bash
git clone https://github.com/elzidanecodes/Task-Management.git
cd Task-Management
```

### 2. Setup Database

Buat database PostgreSQL:

```sql
CREATE DATABASE go_task_manager;
```

Jalankan migration files secara berurutan:

```bash
psql -U <username> -d go_task_manager -f migrations/001_create_users.sql
psql -U <username> -d go_task_manager -f migrations/002_create_projects.sql
psql -U <username> -d go_task_manager -f migrations/003_create_tasks.sql
```

### 3. Konfigurasi Environment

Buat file `.env` di root project:

```env
PORT=8080

DB_URL=postgres://<username>:<password>@localhost:5432/go_task_manager?sslmode=disable

JWT_SECRET=your-secret-key-here
JWT_EXPIRES_IN=24h
```

### 4. Jalankan Server

```bash
go run cmd/api/main.go
```

Server berjalan di `http://localhost:8080`

## API Endpoints

### Auth

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/register` | Register user baru |
| POST | `/api/v1/login` | Login, mendapat JWT token |

### User Profile 🔒

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/profile` | Lihat profile |
| PUT | `/api/v1/profile` | Update profile (name, email) |
| DELETE | `/api/v1/profile` | Hapus akun |

### Projects 🔒

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/projects` | Buat project baru |
| GET | `/api/v1/projects` | List project milik saya |
| GET | `/api/v1/projects/{projectID}` | Detail project |
| PUT | `/api/v1/projects/{projectID}` | Update project (owner only) |
| DELETE | `/api/v1/projects/{projectID}` | Hapus project (owner only) |

### Tasks 🔒

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/projects/{projectID}/tasks` | Buat task baru |
| GET | `/api/v1/projects/{projectID}/tasks` | List tasks di project |
| GET | `/api/v1/projects/{projectID}/tasks/{taskID}` | Detail task |
| PUT | `/api/v1/projects/{projectID}/tasks/{taskID}` | Update task |
| DELETE | `/api/v1/projects/{projectID}/tasks/{taskID}` | Hapus task |

> 🔒 = Memerlukan JWT token di header: `Authorization: Bearer <token>`

## Event System

### Event Types

| Event | Trigger | Payload |
|-------|---------|---------|
| `task.created` | Task baru dibuat | TaskID, ProjectID, Title, Description |
| `task.updated` | Task diupdate | TaskID, Title, OldStatus, NewStatus |
| `task.assigned` | Task di-assign ke user | TaskID, AssigneeID, AssignedBy |
| `task.deleted` | Task dihapus | TaskID, ProjectID |

### Event Flow

```
1. TaskService.CreateTask() berhasil simpan ke DB
2. EventBus.Publish(TaskCreated) → masuk ke channel buffer
3. Worker goroutine pick up event dari channel
4. Worker dispatch ke semua registered handler:
   ├── LogHandler     → log audit trail
   └── NotifyHandler  → simulate notification
5. Jika handler gagal → retry dengan exponential backoff
6. Jika semua retry gagal → DeadLetterHandler
```

### Retry Policy (Default)

| Config | Value |
|--------|-------|
| Max Retries | 3 |
| Initial Delay | 100ms |
| Max Delay | 5s |
| Multiplier | 2x (exponential) |

```
Attempt 0:  execute immediately
Attempt 1:  wait 100ms  → retry
Attempt 2:  wait 200ms  → retry
Attempt 3:  wait 400ms  → retry
ALL FAILED: → DeadLetterHandler
```

### Konfigurasi Worker

Worker bisa dikonfigurasi di `main.go`:

```go
eventWorker := event.NewWorker(eventBus,
    event.WithWorkerCount(5),                    // 5 consumer goroutines
    event.WithRetryPolicy(event.RetryPolicy{     // custom retry
        MaxRetries:   5,
        InitialDelay: 200 * time.Millisecond,
        MaxDelay:     10 * time.Second,
        Multiplier:   2.0,
    }),
    event.WithDeadLetterHandler(func(e event.Event, err error, attempts int) {
        // custom: simpan ke DB, alert ke Slack, dll.
    }),
)
```

## Contoh Request

### Register

```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Zidane","email":"zidane@example.com","password":"password123"}'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"email":"zidane@example.com","password":"password123"}'
```

### Buat Project

```bash
curl -X POST http://localhost:8080/api/v1/projects \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"name":"My Project","description":"Deskripsi project"}'
```

### Buat Task (triggers `task.created` event)

```bash
curl -X POST http://localhost:8080/api/v1/projects/<PROJECT_ID>/tasks \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Task pertama","description":"Deskripsi task"}'
```

### Update Task Status (triggers `task.updated` event)

```bash
curl -X PUT http://localhost:8080/api/v1/projects/<PROJECT_ID>/tasks/<TASK_ID> \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Task pertama","description":"Deskripsi task","status":"DONE"}'
```

## Task Status

Task memiliki 3 status:
- `TODO` — Belum dikerjakan (default)
- `IN_PROGRESS` — Sedang dikerjakan
- `DONE` — Selesai

## License

[MIT](LICENSE)