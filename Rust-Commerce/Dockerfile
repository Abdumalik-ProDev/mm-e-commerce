FROM rust:1.92-bookworm AS builder
WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    pkg-config \
    libssl-dev \
    ca-certificates \
    postgresql \
    && rm -rf /var/lib/apt/lists/*

COPY Cargo.toml Cargo.lock* ./
COPY src ./src
COPY migrations ./migrations
COPY .sqlx ./.sqlx

RUN set -eux; \
    PG_VERSION="$(pg_lsclusters --no-header | awk 'NR==1 {print $1}')"; \
    PG_CLUSTER="$(pg_lsclusters --no-header | awk 'NR==1 {print $2}')"; \
    pg_ctlcluster "${PG_VERSION}" "${PG_CLUSTER}" start; \
    su postgres -c "psql -c \"ALTER USER postgres PASSWORD 'postgres';\""; \
    su postgres -c "createdb rust_commerce"; \
    su postgres -c "psql -d rust_commerce -f /app/migrations/202502120001_init.sql"; \
    DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/rust_commerce cargo build --release; \
    pg_ctlcluster "${PG_VERSION}" "${PG_CLUSTER}" stop

FROM debian:bookworm-slim AS runtime
WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates libssl3 && rm -rf /var/lib/apt/lists/* \
    && useradd -ms /bin/bash appuser

COPY --from=builder /app/target/release/rust-commerce /usr/local/bin/rust-commerce

USER appuser
EXPOSE 8080
CMD ["rust-commerce"]
