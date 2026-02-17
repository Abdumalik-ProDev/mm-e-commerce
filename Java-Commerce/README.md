# Java-Commerce Backend

Production-ready modular monolith e-commerce backend built with Java 25 and Spring Boot.

## Architecture Overview

This codebase uses a **modular monolith** architecture inside a single runtime and Maven module. Logical module boundaries are enforced by package structure and dependency direction:

- `controller -> service -> repository`
- DTOs (Java records) are exposed at API boundaries
- Entities stay internal to domain services
- Cross-module collaboration happens through service interfaces

Base package: `com.ecommerce`

## Module Responsibilities

- `security`: JWT auth, stateless security filter chain, RBAC, auth endpoints
- `user`: user lifecycle, role association, profile operations
- `product`: product catalog, category reference, pageable/filterable queries, Redis caching
- `inventory`: stock levels, reservations, commit/release lifecycle
- `cart`: user cart aggregate and item operations
- `order`: cart-to-order conversion, order state transitions, order history
- `payment`: payment orchestration, idempotency, gateway abstraction + mock adapter
- `common`: global exception model, shared events, shared base classes/utils
- `config`: Redis/JPA/OpenAPI/Async configuration

## Technical Decisions

1. **UUID everywhere**
   - Safer external exposure and cross-boundary correlation.
2. **Provider-agnostic payment core**
   - `PaymentGateway` abstraction allows later Stripe/Adyen adapters.
3. **Domain events for async orchestration**
   - Order and payment workflows coordinate via Spring events and async listeners.
4. **Redis read caching for products**
   - Product reads and searches are cached and explicitly invalidated on writes.
5. **Flyway-only schema control**
   - No JPA auto schema changes in runtime environments.

## Sequence Flows

### Register/Login
1. `POST /api/v1/auth/register`
2. `POST /api/v1/auth/login`
3. Use returned JWT: `Authorization: Bearer <token>`

### Cart -> Order -> Payment
1. Add/update cart items in `/api/v1/carts/me/*`
2. Place order: `POST /api/v1/orders`
3. Inventory reservation event is published
4. Process payment: `POST /api/v1/payments`
5. Payment success event confirms order and commits reservations
6. Payment failure event cancels order and releases reservations

## API Endpoints

Base path: `/api/v1`

### Auth
- `POST /auth/register`
- `POST /auth/login`

### Users
- `GET /users/me`
- `GET /users/{id}` (ADMIN)
- `GET /users` (ADMIN)
- `PUT /users/{id}`
- `DELETE /users/{id}` (ADMIN)

### Products
- `POST /products` (ADMIN)
- `GET /products/{id}`
- `GET /products`
- `PUT /products/{id}` (ADMIN)
- `DELETE /products/{id}` (ADMIN)

### Inventory
- `GET /inventory/{productId}`
- `POST /inventory/{productId}/adjust` (ADMIN)

### Cart
- `GET /carts/me`
- `POST /carts/me/items`
- `PUT /carts/me/items/{itemId}`
- `DELETE /carts/me/items/{itemId}`
- `DELETE /carts/me/items`

### Orders
- `POST /orders`
- `GET /orders/{id}`
- `GET /orders/me`
- `PATCH /orders/{id}/status` (ADMIN/STAFF)

### Payments
- `POST /payments`
- `GET /payments/{orderId}`
- `POST /payments/callback`

## Running Locally

### Prerequisites
- Java 25
- Maven 3.9+
- Docker (optional, for infra/runtime)

### Local Dev Run
```bash
mvn clean spring-boot:run
```

### Run with Docker Compose
```bash
docker compose up --build
```

## Configuration Profiles

- `application.yml`: common defaults
- `application-dev.yml`: local development tuning and SQL verbosity
- `application-prod.yml`: production pool/logging hardening
- `application-test.yml`: integration test profile

## OpenAPI and Actuator

- Swagger UI: `http://localhost:8080/swagger-ui/index.html`
- OpenAPI JSON: `http://localhost:8080/v3/api-docs`
- Health: `http://localhost:8080/actuator/health`

## Database Migrations

Flyway scripts are in `src/main/resources/db/migration` and run automatically on startup.

## Testing

### Unit tests
- Service-layer tests with JUnit 5 + Mockito

### Integration tests
- Controller/security tests with Spring Boot Test + MockMvc
- PostgreSQL via Testcontainers

Run tests:
```bash
mvn clean test
```

## Environment Variables (common)

- `SPRING_PROFILES_ACTIVE`
- `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`
- `REDIS_HOST`, `REDIS_PORT`
- `JWT_SECRET`, `JWT_EXPIRATION_MINUTES`

## Notes

- JWT is stateless; no server-side session state.
- Controllers expose only DTO records.
- Constructor injection is used everywhere.
- Domain exceptions are normalized by `GlobalExceptionHandler`.
