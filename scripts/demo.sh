#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export JWT_SECRET="${JWT_SECRET:-local-demo-secret-change-before-deploy}"
export POSTGRES_HOST_PORT="${POSTGRES_HOST_PORT:-55440}"
command -v docker >/dev/null || { echo 'Docker is required' >&2; exit 1; }
command -v migrate >/dev/null || { echo 'migrate CLI is required' >&2; exit 1; }
command -v go >/dev/null || { echo 'Go is required' >&2; exit 1; }
docker compose up -d --wait postgres
if [[ "$(docker compose exec -T postgres psql -U postgres -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname='ssubench_demo'")" != "1" ]]; then
  docker compose exec -T postgres createdb -U postgres ssubench_demo
fi
migrate -path ./migrations -database "postgres://postgres:postgres@localhost:${POSTGRES_HOST_PORT}/ssubench_demo?sslmode=disable" up
if [[ "$(docker compose exec -T postgres psql -U postgres -d ssubench_demo -Atc "SELECT COUNT(*) FROM users WHERE email IN ('demo.customer@ssubench.local', 'demo.executor@ssubench.local', 'demo.applicant@ssubench.local')")" != "3" ]]; then
  docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U postgres -d ssubench_demo < scripts/seed-demo.sql
fi
export DB_HOST=localhost DB_PORT="$POSTGRES_HOST_PORT" DB_USER=postgres DB_PASSWORD=postgres DB_NAME=ssubench_demo DB_SSL_MODE=disable SERVER_PORT=8080
printf '\nDemo: http://localhost:8080\nCustomer: demo.customer@ssubench.local\nExecutor: demo.executor@ssubench.local\nApplicant: demo.applicant@ssubench.local\nPassword: DemoPass123\n\n'
go run ./cmd/api
