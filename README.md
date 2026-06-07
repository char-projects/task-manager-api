# Task Manager API

Simple REST API built with:

- Go
- Gin
- GORM
- PostgreSQL
- Docker Compose

## Setup

Start PostgreSQL:

```bash
docker compose up -d
```

Install dependencies:

```bash
go mod tidy
```

Run application:

```bash
go run main.go
```

API:

```txt
http://localhost:8080
```

---

## Endpoints

### Health Check

```bash
GET /health
```

### Create Task

```bash
POST /tasks
```

### Get Tasks

```bash
GET /tasks
```

Filter completed:

```bash
GET /tasks?completed=true
```

Search:

```bash
GET /tasks?search=go
```

### Get Task

```bash
GET /tasks/:id
```

### Update Task

```bash
PUT /tasks/:id
```

### Delete Task

```bash
DELETE /tasks/:id
```

### Complete Task

```bash
PATCH /tasks/:id/complete
```