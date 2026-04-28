# Items API

A production-grade REST API for inventory management, built with **Go**, **Gin**, **PostgreSQL**, and **Redis**.

Built following clean architecture principles with a clear separation between handler, service, and repository layers. Includes TDD-style unit tests, Redis caching with automatic invalidation, graceful shutdown, and full Docker support.

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.22 |
| Web Framework | Gin |
| Database | PostgreSQL 16 |
| Cache | Redis 7 |
| Containerisation | Docker + docker-compose |
| Testing | Go testing package (TDD, table-driven) |
| API Docs | Swagger / OpenAPI (swaggo) |

---

## Architecture

```
cmd/server/          ← entrypoint, wires all layers
internal/
  handler/           ← HTTP layer (Gin handlers, request binding, response)
  service/           ← business logic, cache orchestration
  repository/        ← data access (PostgreSQL via sqlx)
  domain/            ← entities, request types, sentinel errors
  middleware/        ← logger, recovery
pkg/
  database/          ← PostgreSQL connection pool
  cache/             ← Redis client setup
migrations/          ← SQL migration files
```

The service layer depends on the `ItemRepository` **interface**, not the concrete PostgreSQL type. This makes the service fully unit-testable with a hand-rolled mock — no test database required.

---

## Getting Started

### Option A — Docker (recommended, one command)

```bash
git clone https://github.com/nischitha/items-api
cd items-api
docker-compose up --build
```

The API will be available at `http://localhost:8080`.  
PostgreSQL migration runs automatically on first start.

### Option B — Local

**Prerequisites:** Go 1.22+, PostgreSQL 16, Redis 7

```bash
# 1. Clone and configure
git clone https://github.com/nischitha/items-api
cd items-api
cp .env.example .env   # edit DB_PASSWORD etc. as needed

# 2. Install dependencies
go mod download

# 3. Run migration
make migrate

# 4. Start server
make run
```

---

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/items` | List all items |
| GET | `/api/v1/items/:id` | Get item by ID |
| POST | `/api/v1/items` | Create new item |
| PUT | `/api/v1/items/:id` | Update item |
| DELETE | `/api/v1/items/:id` | Delete item |
| GET | `/health` | Health check |

### Create item — example request

```bash
curl -X POST http://localhost:8080/api/v1/items \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop Stand",
    "description": "Aluminium adjustable laptop stand",
    "quantity": 50,
    "price": 39.99
  }'
```

### Response

```json
{
  "id": "a1b2c3d4-...",
  "name": "Laptop Stand",
  "description": "Aluminium adjustable laptop stand",
  "quantity": 50,
  "price": 39.99,
  "created_at": "2026-04-24T10:00:00Z",
  "updated_at": "2026-04-24T10:00:00Z"
}
```

---

## Caching Strategy

- `GET /items` and `GET /items/:id` are cached in Redis with a 5-minute TTL
- `POST`, `PUT`, and `DELETE` automatically invalidate relevant cache keys
- The service degrades gracefully if Redis is unavailable — requests fall through to PostgreSQL

---

## Running Tests

```bash
make test
```

Tests are written TDD-style with table-driven cases. The service layer is tested with a hand-rolled mock repository — no real database or Redis instance needed.

```
=== RUN   TestGetAll
=== RUN   TestGetAll/returns_all_items_successfully
=== RUN   TestGetAll/returns_empty_slice_when_no_items
=== RUN   TestGetAll/propagates_repository_error
--- PASS: TestGetAll (0.00s)
...
```

---

## Swagger Docs

```bash
# Install swag CLI once
go install github.com/swaggo/swag/cmd/swag@latest

# Generate docs
make swagger

# Docs available at:
http://localhost:8080/swagger/index.html
```

---

## Author

**Nischitha Raveendra Kumar** — Cloud & Backend Engineer  
[LinkedIn](https://www.linkedin.com/in/nischitha-raveendra-kumar-466420130/) · [GitHub](https://github.com/nischitha)

---

---

# Items API (Deutsch)

Eine produktionsreife REST-API für Lagerverwaltung, entwickelt mit **Go**, **Gin**, **PostgreSQL** und **Redis**.

Das Projekt folgt der Clean-Architecture-Philosophie mit klarer Trennung von Handler-, Service- und Repository-Schicht. Enthält TDD-Unittests, Redis-Caching mit automatischer Invalidierung, Graceful Shutdown und vollständigem Docker-Support.

## Schnellstart

```bash
git clone https://github.com/nischitha/items-api
cd items-api
docker-compose up --build
```

Die API ist erreichbar unter `http://localhost:8080`.

## Tests ausführen

```bash
make test
```

Tests sind nach TDD-Prinzip mit table-driven Test Cases geschrieben. Die Service-Schicht wird mit einem handgeschriebenen Mock-Repository getestet — keine echte Datenbank erforderlich.
