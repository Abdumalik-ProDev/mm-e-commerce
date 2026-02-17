# Kotlin Commerce (Modular Monolith)

A modular monolith E-Commerce backend built with idiomatic Kotlin and Spring Boot.

## Stack
- Kotlin
- Spring Boot
- PostgreSQL
- Redis
- Flyway
- Docker
- JUnit 5 + Mockk

## Architecture
Strict layered modular monolith:

```text
com.example.ecommerce
├── shared
│   ├── config
│   ├── error
│   ├── events
│   └── security
└── modules
    ├── auth
    │   ├── domain
    │   ├── application
    │   ├── infrastructure
    │   └── api
    ├── catalog
    │   ├── domain
    │   ├── application
    │   ├── infrastructure
    │   └── api
    ├── cart
    │   ├── domain
    │   ├── application
    │   ├── infrastructure
    │   └── api
    └── order
        ├── domain
        ├── application
        ├── infrastructure
        └── api
```

Layer rules:
- `api` -> `application`
- `application` -> `domain`
- `infrastructure` implements `domain` ports
- `domain` has no Spring framework coupling

## Key Features
- Data classes for request/response DTOs
- Sealed error model (`AppError`)
- Coroutine-based service/controller methods
- JWT auth with stateless Spring Security filter
- RBAC with `CUSTOMER` / `ADMIN`
- Redis caching for catalog reads
- Redis-backed cart storage
- Domain events (`OrderPlacedEvent`)
- Flyway DB migrations
- Jakarta Bean Validation

## Local Run

### 1) Run with Docker Compose
```bash
docker compose up --build
```

App: `http://localhost:8080`

Default bootstrap admin (can be overridden via env):
- Email: `admin@shop.local`
- Password: `Admin@12345`

### 2) Run without Docker (if you have Gradle)
```bash
gradle clean bootRun
```

Set env vars as needed:
- `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`
- `REDIS_HOST`, `REDIS_PORT`
- `BOOTSTRAP_ADMIN_ENABLED`, `BOOTSTRAP_ADMIN_EMAIL`, `BOOTSTRAP_ADMIN_PASSWORD`, `BOOTSTRAP_ADMIN_FULL_NAME`

## API Overview

### Auth
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`

### Catalog
- `GET /api/v1/products` (public)
- `GET /api/v1/products/{id}` (public)
- `POST /api/v1/products` (`ADMIN`)
- `PUT /api/v1/products/{id}` (`ADMIN`)
- `DELETE /api/v1/products/{id}` (`ADMIN`)

### Cart
- `GET /api/v1/cart` (`CUSTOMER`/authenticated)
- `POST /api/v1/cart/items` (`CUSTOMER`/authenticated)
- `DELETE /api/v1/cart/items/{productId}` (`CUSTOMER`/authenticated)
- `DELETE /api/v1/cart` (`CUSTOMER`/authenticated)

### Orders
- `POST /api/v1/orders` (`CUSTOMER`/authenticated)
- `GET /api/v1/orders` (`CUSTOMER`/authenticated)
- `GET /api/v1/orders/{id}` (`CUSTOMER`/authenticated)
- `GET /api/v1/orders/admin/all` (`ADMIN`)

### Admin User Management
- `PATCH /api/v1/admin/users/{userId}/role` (`ADMIN`)

## JWT
The app reads JWT config from `application.yml`:

```yaml
security:
  jwt:
    secret: <base64-secret>
    issuer: kotlin-commerce
    expiration-minutes: 180
```

Replace the default secret in production.

## Testing
```bash
gradle test
```

Included unit tests:
- `AuthServiceTest`
- `OrderServiceTest`

## Flyway
Migration scripts live in:
- `src/main/resources/db/migration`

Current migration:
- `V1__init.sql`
- `V2__add_query_indexes_and_constraints.sql`

## Docker Files
- `Dockerfile` builds and runs Spring Boot app
- `docker-compose.yml` orchestrates app + PostgreSQL + Redis

## Notes
- This is a modular monolith, not microservices.
- Module boundaries are kept explicit in package structure and dependency direction.
- Primary key columns (like `id`) are already indexed by PostgreSQL automatically; additional indexes are added only for query paths to avoid unnecessary index overhead.
