#!/usr/bin/env bash
set -euo pipefail

DSN="${POSTGRES_DSN_HOST:-${POSTGRES_DSN:-}}"
: "${DSN:?POSTGRES_DSN_HOST or POSTGRES_DSN is required}"
migrate -path ./migrations -database "$DSN" down 1
