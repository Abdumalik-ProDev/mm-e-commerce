# Modular Monolith E‑Commerce — Multi-language Reference

Welcome to the Modular Monolith E‑Commerce collection — a curated portfolio of production-ready modular monolith e‑commerce backends implemented in several languages and frameworks. Each subfolder is a standalone codebase that follows the modular‑monolith pattern (vertical slices / modules with clear boundaries) and implements a common feature set: users/auth, products/catalog, cart, orders, payments, inventory, and common infra (Postgres, Redis, background workers).

This repository is intended as a reference and workshop for architecture, implementation patterns, and cross-language comparisons for building robust e‑commerce backends.

Contents
- `C#-Commerce/` — .NET 8 modular monolith (ASP.NET Core, EF Core, MediatR, Redis)
- `Go-Commerce/` — Go modular monolith (Gin, Postgres, Redis, migrations, workers)
- `Py-Commerce/` — Python modular monolith (FastAPI, async SQLAlchemy, ARQ, Alembic)
- `Java-Commerce/` — Java/Spring Boot modular monolith (Spring Boot, Flyway)
- `Kotlin-Commerce/` — Kotlin/Spring Boot modular monolith (Coroutines, Flyway)
- `Rust-Commerce/` — Rust modular monolith (Actix Web, SQLx, Tokio)

Why this collection
- Compare how the same architectural pattern (modular monolith) is implemented in different stacks.
- Reusable patterns: JWT auth, RBAC, caching, outbox/events, background workers, migrations, CI/dev ergonomics.
- Ready-to-run examples (Docker + Compose) so you can experiment quickly.

Quick start (choose a subproject)
1. Pick a folder, e.g. `C#-Commerce` or `Go-Commerce`.
2. Read that subproject's `README.md` for stack-specific instructions and env configuration (examples below link to each).
3. Use Docker Compose for a full-stack run or follow local dev steps inside the chosen folder.

Repository-wide conventions
- Base API prefix: `/api` or `/api/v1` (see each implementation).
- Authentication: JWT (access + refresh) with role-based access control (admin/customer/seller in some implementations).
- Persistence: PostgreSQL as single source of truth, Flyway/Alembic/migrations present per project.
- Cache: Redis for product/read caching, token blacklists, transient stores.
- Background jobs: workers/processors implemented per stack (ARQ, Go workers, hosted services, Tokio tasks).

Per-project summaries

- **C#-Commerce** — .NET 8, ASP.NET Core, EF Core, MediatR, FluentValidation, Serilog, Redis. Docker Compose and local `dotnet run` flows are supported. See [C#-Commerce/README.md](C#-Commerce/README.md).

- **Go-Commerce** — Go (1.25+), Gin, Postgres, Redis, transactional outbox pattern, migrations tooling. `Makefile` helpers and `docker compose` are available. See [Go-Commerce/README.md](Go-Commerce/README.md).

- **Py-Commerce** — FastAPI with async SQLAlchemy, asyncpg, Redis, ARQ workers, Alembic migrations. Run locally with `uvicorn` or via Docker Compose. See [Py-Commerce/README.md](Py-Commerce/README.md).

- **Java-Commerce** — Java 25 + Spring Boot, Flyway migrations, OpenAPI, Actuator, Testcontainers-based integration tests. See [Java-Commerce/README.md](Java-Commerce/README.md).

- **Kotlin-Commerce** — Kotlin + Spring Boot, coroutine-friendly services, Flyway, Redis-backed cart/cache. See [Kotlin-Commerce/README.md](Kotlin-Commerce/README.md).

- **Rust-Commerce** — Rust, Actix Web, SQLx/Postgres with compile-time checks, Redis, `tracing` logs. See [Rust-Commerce/README.md](Rust-Commerce/README.md).

Common instructions (Docker)
1. Ensure Docker and Docker Compose are installed and running.
2. From the chosen subproject directory run:

```bash
docker compose up --build
```

3. Open the project's Swagger/OpenAPI or health endpoints as described in that project's README.

Local development
- Each language folder contains local dev instructions and dev scripts. Typical pattern:
  - Copy and edit `.env.example` or `appsettings.json` as needed
  - Start required infra: PostgreSQL + Redis (via `docker compose up postgres redis -d`)
  - Run migrations (Flyway / Alembic / custom scripts)
  - Start the app using the native runner (`dotnet run`, `go run`, `uvicorn`, `mvn spring-boot:run`, `gradle bootRun`, `cargo run`)

Testing
- Each subproject includes unit and integration tests. Run them using the native test tooling documented in that subproject (xUnit, `go test`, pytest, Maven/Gradle test, `cargo test`).

Contributing
- This repository is organized as separate language folders. To contribute:
  1. Pick a subproject and open an issue describing the change.
 2. Follow that subproject's contribution and coding style.
 3. Keep changes scoped to the chosen subproject unless you propose a cross-cutting improvement (e.g., new repository template).

License
- No license file in the root; each subproject may include its own license. If you want a repo-wide license, add a `LICENSE` file at the root (MIT is a common choice).

Author
- Abdumalik-ProDev