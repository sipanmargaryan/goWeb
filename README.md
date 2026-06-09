# GoWeb

A REST API built with Go, Gin, PostgreSQL, GORM, Docker, and Swagger/OpenAPI.

## Tech Stack

* Go 1.25
* Gin
* PostgreSQL
* GORM
* Docker & Docker Compose
* Air (Hot Reload)
* Swagger / OpenAPI

---

## Project Structure

```text
.
├── cmd
│   └── api
│       └── main.go
│
├── docs
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
│
├── internal
│   ├── config
│   │   └── config.go
│   │
│   ├── database
│   │   └── database.go
│   │
│   └── user
│       ├── dto.go
│       ├── handler.go
│       ├── model.go
│       ├── repository.go
│       └── service.go
│
├── migrations
│
├── .air.toml
├── .env
├── Dockerfile
├── Dockerfile.dev
├── docker-compose.yml
├── Makefile
├── go.mod
└── go.sum
```

---

## Prerequisites

* Docker
* Docker Compose

Optional:

* Go 1.25+
* Swag CLI

---

## Environment Variables

Create a `.env` file:

```env
APP_PORT=8080

DB_HOST=postgres
DB_PORT=5432

DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=mydb
```

---

## Getting Started

Build Docker images:

```bash
make build
```

Run containers in the background:

```bash
make up
```

Run and attach logs:

```bash
make run
```

Stop containers:

```bash
make down
```

Remove containers and volumes:

```bash
make clean
```

---

## Development

Start development environment:

```bash
make dev
```

Features:

* Hot reload with Air
* PostgreSQL running in Docker
* Automatic rebuild on file changes

---

## Swagger Documentation

Generate Swagger docs:

```bash
make swagger
```

Swagger UI:

```text
http://localhost:8080/swagger/index.html
```

Swagger JSON:

```text
http://localhost:8080/swagger/doc.json
```

Regenerate documentation after adding or modifying Swagger annotations.

---

## Available Make Commands

```bash
make build
make run
make up
make down
make restart
make logs
make shell
make db
make swagger
make test
make fmt
make tidy
make clean
```

---

## API Architecture

```text
Request
   │
   ▼
Handler
   │
   ▼
Service
   │
   ▼
Repository
   │
   ▼
PostgreSQL
```

### Handler

Responsible for:

* Request validation
* Parsing request data
* HTTP responses

### Service

Responsible for:

* Business logic
* Application rules

### Repository

Responsible for:

* Database operations
* Data persistence

---

## Database Access

Connect to PostgreSQL container:

```bash
make db
```

---

## Testing

Run tests:

```bash
make test
```

---

## Formatting

Format code:

```bash
make fmt
```

Clean dependencies:

```bash
make tidy
```

---


