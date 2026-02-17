# Rust Commerce (Modular Monolith)

Production-ready e-commerce backend built with Rust stable, Actix Web, SQLx/PostgreSQL, Redis, Tokio, and Docker.

## Stack
- Rust (stable)
- Actix Web
- SQLx (PostgreSQL)
- Redis
- Tokio
- Docker / Docker Compose

## Architecture
```text
src/
  api/
  application/
  config/
  domain/
  errors/
  infrastructure/
```

## Modules
- User
- Product
- Cart
- Order
- Payment
- Inventory

## Features
- JWT auth middleware
- RBAC (`Admin`, `Customer`)
- SQLx query macros (`query!` / `query_as!` pattern)
- Repository traits and PostgreSQL implementations
- Redis caching for product data
- Background tasks (stale order cancellation, refresh token cleanup)
- Custom error mapping via `ResponseError`
- Structured JSON logging via `tracing`
- Env-driven config
- Consistent `Result<T, AppError>` usage
- Unit tests with trait mocks

## Quick Start
1. Start services:
```bash
docker compose up -d postgres redis
```

Default host port mappings are conflict-safe:
- Postgres: `55432 -> 5432` (container)
- Redis: `56379 -> 6379` (container)
- App: `58080 -> 8080` (container)

Override if needed:
```bash
APP_HOST_PORT=8080 POSTGRES_HOST_PORT=5432 REDIS_HOST_PORT=6379 docker compose up -d
```

2. Run app locally:
```bash
cargo run
```

`.env` is host-oriented (`localhost` for Postgres/Redis). In Docker Compose, the `app` service uses container DNS names (`rust_commerce_postgres`, `rust_commerce_redis`) via explicit `environment` entries.

3. Health check:
```bash
curl http://localhost:58080/health
```

## API (v1)
### Auth
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout` (auth)

### User
- `GET /api/v1/users/me` (auth)
- `GET /api/v1/admin/users` (admin)

### Product
- `GET /api/v1/products`
- `GET /api/v1/products/{id}`
- `POST /api/v1/admin/products` (admin)
- `PATCH /api/v1/admin/products/{id}` (admin)
- `DELETE /api/v1/admin/products/{id}` (admin)

### Cart
- `GET /api/v1/cart` (auth)
- `POST /api/v1/cart/items` (auth)
- `PATCH /api/v1/cart/items/{item_id}` (auth)
- `DELETE /api/v1/cart/items/{item_id}` (auth)

### Order
- `POST /api/v1/orders/checkout` (auth)
- `GET /api/v1/orders/{id}` (auth)
- `GET /api/v1/orders` (auth)
- `GET /api/v1/admin/orders` (admin)

### Payment
- `POST /api/v1/payments/{order_id}/initiate` (auth)
- `POST /api/v1/payments/{order_id}/confirm` (auth)
- `GET /api/v1/payments/{order_id}` (auth)

### Inventory
- `GET /api/v1/admin/inventory/{product_id}` (admin)
- `PATCH /api/v1/admin/inventory/{product_id}` (admin)

## SQLx Compile-Time Query Checks
Use SQLx offline metadata:
```bash
# with Postgres running and DATABASE_URL set
cargo sqlx prepare -- --all-targets
```
This generates `.sqlx/` metadata committed in repo.

If SQLx macros fail with hostname lookup errors during `cargo check`, verify `DATABASE_URL` is reachable from where cargo runs:
- Host cargo run/check: use `localhost` in `DATABASE_URL`.
- Cargo inside app container: use container DNS (`rust_commerce_postgres` / `rust_commerce_redis`) handled by compose overrides.

## Test
```bash
cargo test
```

## Docker
```bash
docker compose up --build
```

Note: the Docker builder stage compiles SQLx macros against a temporary PostgreSQL instance created inside the build container, so image builds do not depend on host `DATABASE_URL` DNS.
