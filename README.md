# 📋 Task Management API

RESTful API untuk manajemen task dan project, dibangun dengan **Go** menggunakan standard library `net/http`.

## Tech Stack

- **Go 1.25** — Backend API
- **PostgreSQL** — Database
- **JWT (HS256)** — Authentication
- **bcrypt** — Password hashing

## Project Structure

```
.
├── cmd/api/main.go              # Entry point
├── internal/
│   ├── config/                  # Database configuration
│   ├── handler/                 # HTTP handlers (controllers)
│   ├── middleware/               # JWT auth, logger, recovery
│   ├── model/                   # Data models
│   ├── repository/              # Database access layer
│   ├── response/                # Standardized API response
│   ├── service/                 # Business logic
│   └── utils/                   # JWT token generation
└── migrations/                  # SQL migration files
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

### Buat Task

```bash
curl -X POST http://localhost:8080/api/v1/projects/<PROJECT_ID>/tasks \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Task pertama","description":"Deskripsi task"}'
```

### Update Task Status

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