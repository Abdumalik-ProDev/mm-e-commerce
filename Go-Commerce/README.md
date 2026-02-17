# Go-Commerce Backend

Production-ready modular monolith E-Commerce backend built with Go, Gin, PostgreSQL, Redis, and Docker.

## Architecture

- `cmd/api`: application bootstrap and dependency wiring
- `internal/domain`: entities, repository interfaces, domain rules/errors
- `internal/application`: service layer, DTOs, ports, orchestration
- `internal/infrastructure`: Postgres/Redis adapters, security, config, workers
- `internal/interfaces/http`: Gin handlers, middleware, router, response envelopes

## Features

- JWT authentication (access + refresh)
- RBAC (`admin`, `seller`, `customer`)
- Validation and standardized error responses
- Transactional checkout and payment handling
- Redis cache for product list (`products:list:v{version}:{sha1(query)}`)
- Transactional outbox + Redis pub/sub (`orders.events.v1`)
- Structured logging with `log/slog`
- Graceful shutdown for HTTP and workers
- Service-layer unit tests with mock repositories

## Modules

- User
- Product
- Inventory
- Cart
- Order
- Payment (mock: fails when token starts with `fail_`)

## Prerequisites

- Go 1.25+
- Docker + Docker Compose
- `golang-migrate` CLI (for local migration commands)

## Configuration

1. Copy `.env.example` to `.env`.
2. Set `JWT_SECRET` to a strong secret.

Important envs:

- `HTTP_ADDR` (default `:8080`)
- `POSTGRES_PORT` (default `5433`, host port mapped to container `5432`)
- `POSTGRES_DSN` (container-to-container DSN; app uses this inside Docker network)
- `POSTGRES_DSN_HOST` (host-to-container DSN; migration scripts use this by default)
- `REDIS_ADDR`
- `PAYMENT_MODE` (`sync` or `async`)
- `OUTBOX_POLL_INTERVAL`
- `OUTBOX_BATCH_SIZE`
- `MIGRATIONS_PATH` (default `./migrations`; set to `/app/migrations` in Docker)

## Run with Docker Compose

```bash
docker compose up -d --build
```

Postgres is exposed on host port `5433` by default to avoid conflicts with a local Postgres running on `5432`.
Migrations are applied automatically on app startup in both local and Docker runs.

## Migrations

```bash
cp .env.example .env
source .env
./scripts/migrate-up.sh
```

Rollback one migration:

```bash
./scripts/migrate-down.sh
```

## Run locally

```bash
cp .env.example .env
# update DSN/Redis for local host if needed
make run
```

## Run tests

```bash
make test
```

## API base

`/api/v1`

## OpenAPI / Swagger

- Generated artifacts:
- `docs/swagger.yaml`
- `docs/swagger.json`
- `docs/docs.go`
- Swagger UI endpoint:
- `GET /swagger/index.html`
- Browser URL:
- `http://localhost:8080/swagger/index.html`

Regenerate docs after endpoint/comment changes:

```bash
make swagger
```

### Auth

- `POST /auth/register`
- `POST /auth/login`
- `POST /auth/refresh`
- `POST /auth/logout`

### User

- `GET /users/me`
- `PATCH /users/me`
- `GET /admin/users` (admin)
- `POST /admin/users/sellers` (admin)

### Product

- `GET /products`
- `GET /products/:id`
- `POST /products` (seller/admin)
- `PATCH /products/:id` (seller/admin)
- `DELETE /products/:id` (seller/admin)

### Inventory

- `GET /inventory/:productID`
- `PUT /inventory/:productID` (seller/admin)

### Cart (customer)

- `GET /cart`
- `POST /cart/items`
- `PATCH /cart/items/:itemID`
- `DELETE /cart/items/:itemID`
- `DELETE /cart`

### Order

- `POST /orders/checkout` (customer)
- `GET /orders`
- `GET /orders/:id`

### Payment

- `POST /payments/:orderID/pay`

## Sample flow (curl)

Register customer:

```bash
curl -X POST localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"customer@example.com","password":"StrongPass123","full_name":"Customer"}'
```

Login:

```bash
curl -X POST localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"customer@example.com","password":"StrongPass123"}'
```

Use access token:

```bash
curl -H "Authorization: Bearer <ACCESS_TOKEN>" localhost:8080/api/v1/cart
```

## Health endpoints

- `GET /health/live`
- `GET /health/ready`
