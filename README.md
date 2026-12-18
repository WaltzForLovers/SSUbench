<div align="center">

# SSUbench

**A task marketplace API with virtual point payments.**

Customers publish tasks, executors apply, and points move after the customer accepts the work.

[![Version](https://img.shields.io/badge/version-0.1.0--alpha.1-orange)](https://github.com/WaltzForLovers/_SSUbench/tree/v0.1.0-alpha.1)
[![Test](https://github.com/WaltzForLovers/_SSUbench/actions/workflows/test.yml/badge.svg)](https://github.com/WaltzForLovers/_SSUbench/actions/workflows/test.yml)
![Go](https://img.shields.io/badge/Go-1.25.4-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

**Current stage:** backend alpha. There is no browser interface or hosted demo yet.

</div>

## What it does

1. A customer registers and receives an initial balance of demonstration points.
2. The customer creates a draft and publishes it. Executors can apply once each.
3. The customer accepts one bid. The selected executor marks the work ready.
4. The customer confirms the work. A database transaction transfers the reward and records one payment.

The API also provides profiles, payment history, and admin account blocking. Drafts are visible only to their owners. A task owner sees all bids on that task; an executor sees their own bids. Blocked accounts cannot continue using existing tokens.

Points have no cash value. Real payments, refunds, disputes, messaging, and notifications are outside this alpha release.

## Versions

| Version | Stage | Scope |
| --- | --- | --- |
| [0.1.0-alpha.1](https://github.com/WaltzForLovers/_SSUbench/tree/v0.1.0-alpha.1) | Backend preview | Core task and payment flow, access rules, migrations, tests, and API documentation |
| 0.1.0-beta.1 | Planned | Browser interface and complete local demo |

The first tagged build reports its version with `go run ./cmd/api --version`. Pre-`1.0` versions may change the API. Alpha means the end-to-end product is incomplete; beta means the intended workflow is present and undergoing broader testing. See the [changelog](CHANGELOG.md) for release details.

## Architecture

```mermaid
flowchart LR
    client[API client] --> handler[HTTP handlers]
    handler --> service[Business services]
    service --> repo[Repositories]
    repo --> postgres[(PostgreSQL)]
```

| Directory | Responsibility |
| --- | --- |
| `cmd/api` | Server entry point and dependency wiring |
| `internal/config` | Environment configuration |
| `internal/domain` | Entities, states, and domain errors |
| `internal/handler` | Routes, validation, and JSON responses |
| `internal/middleware` | Authentication, role checks, logging, and recovery |
| `internal/service` | Task, bid, account, and payment rules |
| `internal/repo` | PostgreSQL queries |
| `migrations` | Numbered database schema changes |
| `docs/openapi.yaml` | HTTP API contract |

Task states:

```text
draft ──publish──> published ──accept bid──> in_progress
  │                    │                           │
  └──cancel────────────┴──cancel                   └──mark ready──> awaiting_confirmation ──confirm + pay──> paid
```

`cancelled` and `paid` are terminal. See [product rules](docs/product-rules.md) for the full state and access model.

## Run locally

Requirements: Go 1.25.4, Docker with Compose, and the [`migrate` CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate). The commands below run the API on the host and PostgreSQL in Docker.

```bash
git clone https://github.com/WaltzForLovers/_SSUbench.git
cd _SSUbench
cp .env.example .env
make docker-up
make migrate-up
make run
```

The API listens on `http://localhost:8080`. `.env.example` contains local development values. Set a new, private `JWT_SECRET` before running anywhere beyond a local demo. `make docker-down` stops the database container; its volume persists.

To run both services in containers, set `JWT_SECRET` in `.env`, apply migrations, then run `docker compose up --build`. The application container does not apply migrations automatically.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `SERVER_PORT` | `8080` | HTTP port |
| `SERVER_READ_TIMEOUT` / `SERVER_WRITE_TIMEOUT` / `SERVER_IDLE_TIMEOUT` | `10s` / `10s` / `60s` | HTTP timeouts |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | `localhost`, `5432`, `postgres`, `postgres`, `ssubench` | PostgreSQL connection |
| `DB_SSL_MODE` | `disable` | PostgreSQL TLS mode |
| `JWT_SECRET` | Required | JWT signing secret |
| `JWT_TTL` | `24h` | Token lifetime |
| `INITIAL_BALANCE` | `1000` | Points given to a new account |
| `LOG_LEVEL` | `debug` | JSON log level |

`make migrate-up` uses the local database values above. For another database, call `migrate` with its URL directly. Never point test runs at a database containing real data.

## API

The complete contract, request examples, and response schemas are in [OpenAPI](docs/openapi.yaml). All protected endpoints use `Authorization: Bearer <token>` and return JSON in a `data` or `error` envelope.

| Area | Routes | Access |
| --- | --- | --- |
| Authentication | `POST /auth/register`, `POST /auth/login` | Public |
| Profiles and accounts | `GET /users/me`, `GET /users`, `PATCH /users/{id}/block`, `PATCH /users/{id}/unblock` | Signed-in user; listing and blocking require admin |
| Tasks | `GET /tasks`, `GET /tasks/{id}`, `POST /tasks`, `PATCH /tasks/{id}/publish`, `/cancel`, `/complete`, `/confirm` | Signed-in user; mutations require the relevant role and ownership |
| Bids | `GET /tasks/{id}/bids`, `POST /tasks/{id}/bids`, `PATCH /tasks/{id}/bids/{bid_id}/accept` | Signed-in user; bid creation requires executor, acceptance requires owner |
| Payments | `GET /payments` | Payer or payee sees their own history |

Register a customer:

```bash
curl -sS -X POST http://localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"customer@example.com","password":"password123","role":"customer"}'
```

The response contains `data.token`. Register a second account with role `executor` to walk through the task workflow. Public registration cannot create admins.

## Tests and development

```bash
make test                 # unit tests; integration tests skip without a test DSN
go test ./...             # same command used in CI
make build                # builds bin/api
```

Integration tests require a **dedicated, migrated** PostgreSQL database. They create records:

```bash
SSUBENCH_TEST_DSN='postgres://postgres:postgres@localhost:5432/ssubench_test?sslmode=disable' go test ./...
```

They cover the complete HTTP workflow, access rules, blocked accounts, concurrent bid selection, and exactly-once payment. GitHub Actions starts PostgreSQL, applies migrations, checks formatting, and runs the tests. See [CONTRIBUTING.md](CONTRIBUTING.md) for the contribution workflow.

## Roadmap

- Browser interface for customers and executors, followed by a reproducible demo.
- Clearer error handling and migration testing against supported PostgreSQL versions.
- User feedback on the core workflow before adding search, notifications, or more complex marketplace features.

## License

[MIT](LICENSE)
