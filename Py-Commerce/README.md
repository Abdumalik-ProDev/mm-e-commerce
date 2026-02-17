# Py-Commerce Backend

Production-ready modular monolith e-commerce backend built with FastAPI, async SQLAlchemy 2.0, asyncpg, Redis, ARQ, Alembic, and UV.

## Architecture

```text
app/
  core/             # config, exceptions, security, pagination, DI providers
  domain/           # domain entities and repository protocols
  application/      # module use-cases/services
  infrastructure/   # SQLAlchemy models/repos, redis adapters, payment adapters, workers
  api/              # app dependencies, schemas, routers, exception handlers
  tests/            # async pytest service tests + API smoke tests
```

Modules:
- User
- Product
- Cart
- Order
- Payment
- Inventory

## Key Features

- JWT auth with access + refresh rotation
- RBAC using role-permission matrix (`users:*`, `products:*`, `inventory:*`, etc.)
- Async FastAPI endpoints
- Async SQLAlchemy + asyncpg
- Redis caching + refresh token blacklist
- ARQ background jobs for order/payment workflows
- Alembic migrations (async setup)
- Custom exception hierarchy with standardized error envelope
- Cursor pagination (`items`, `next_cursor`, `limit`)
- OpenAPI docs (`/docs`, `/openapi.json`)

## API Surface

Base path: `/api/v1`

- Auth:
  - `POST /auth/register`
  - `POST /auth/login`
  - `POST /auth/refresh`
  - `POST /auth/logout`
  - `GET /auth/me`
- Users/Admin:
  - `GET /users`
  - `GET /users/{user_id}`
  - `PATCH /users/{user_id}`
  - `POST /users/{user_id}/roles`
  - `DELETE /users/{user_id}/roles/{role}`
- Products:
  - `GET /products`
  - `GET /products/{product_id}`
  - `POST /products`
  - `PATCH /products/{product_id}`
  - `DELETE /products/{product_id}`
- Cart:
  - `GET /cart`
  - `POST /cart/items`
  - `PATCH /cart/items/{item_id}`
  - `DELETE /cart/items/{item_id}`
  - `DELETE /cart/items`
- Orders:
  - `POST /orders/checkout`
  - `GET /orders`
  - `GET /orders/{order_id}`
  - `POST /orders/{order_id}/cancel`
- Payments:
  - `POST /payments/intents`
  - `POST /payments/{payment_id}/confirm`
  - `POST /payments/webhooks/{provider}`
- Inventory:
  - `GET /inventory`
  - `PATCH /inventory/{product_id}/adjust`
  - `GET /inventory/low-stock`

## Local Development with UV

1. Install dependencies:

```bash
uv sync --group dev
```

2. Run database migrations:

```bash
uv run alembic upgrade head
```

3. Start API:

```bash
uv run uvicorn app.main:app --reload --host 0.0.0.0 --port 8000
```

4. Start ARQ worker:

```bash
uv run arq app.infrastructure.workers.arq_worker.WorkerSettings
```

## Docker

Run full stack:

```bash
docker compose up --build
```

Services:
- API: `http://localhost:8000`
- Docs: `http://localhost:8000/docs`
- PostgreSQL: `localhost:5432`
- Redis: `localhost:6379`

## Migrations

Create migration:

```bash
uv run alembic revision --autogenerate -m "your message"
```

Apply migration:

```bash
uv run alembic upgrade head
```

## Testing

Run async test suite:

```bash
uv run pytest
```

Included:
- Service-layer async tests
- API smoke tests
- Infra integration placeholders (skipped by default)

## Operational Notes

- Rotate `JWT_SECRET_KEY` in production.
- Keep access token TTL short and refresh token revocation active.
- Use idempotency keys for payment intent/confirm requests.
- Inventory reservations are temporary and reconciled via worker jobs.
- Keep Alembic migration history linear and deterministic.

## Environment

Copy `.env.example` and adapt values for deployment environments.
