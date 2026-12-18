<div align="center">

# SSUbench

**A task marketplace with virtual point payments.**

Customers publish tasks, executors apply, and points move after the customer accepts the work.

[![Version](https://img.shields.io/badge/version-0.0.3-blue)](https://github.com/WaltzForLovers/_SSUbench/tree/v0.0.3)
[![Test](https://github.com/WaltzForLovers/_SSUbench/actions/workflows/test.yml/badge.svg)](https://github.com/WaltzForLovers/_SSUbench/actions/workflows/test.yml)
![Go](https://img.shields.io/badge/Go-1.25.4-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

**Current stage:** a local browser application for the complete customer and executor workflow. There is no hosted demo yet.

</div>

## What it does

1. A customer registers and receives an initial balance of demonstration points.
2. The customer creates a draft and publishes it. Executors can apply once each.
3. The customer accepts one bid and reserves its reward. The executor submits a result note and optional URL.
4. The customer confirms the work. A database transaction transfers the reward and records one payment.

The interface and API also provide display names, available and reserved balances, payment history, and admin account blocking. Drafts are visible only to their owners. A task owner sees all bids on that task; an executor sees their own bids. Blocked accounts cannot continue using existing tokens.

Points have no cash value. Real payments, refunds, disputes, messaging, and notifications are not implemented.

## Versions

| Version | Stage | Scope |
| --- | --- | --- |
| [0.0.3](https://github.com/WaltzForLovers/_SSUbench/tree/v0.0.3) | Demo and workflow polish | Server-side work filters and counts, draft editing, reproducible demo, and screenshots |
| [0.0.2](https://github.com/WaltzForLovers/_SSUbench/tree/v0.0.2) | Browser workflow | Embedded interface, profiles, work submissions, point reservations, and pagination |
| [0.0.1](https://github.com/WaltzForLovers/_SSUbench/tree/v0.0.1) | Backend foundation | Core task and payment flow, access rules, migrations, tests, and API documentation |

The current build reports its version with `go run ./cmd/api --version`. Development versions use numeric tags such as `v0.0.1`, `v0.0.2`, and `v0.1.0`; APIs may change before `1.0.0`. See the [changelog](CHANGELOG.md) for release details.

## Interface

The embedded interface has Russian text and responsive layouts for desktop and mobile. Customers create and publish tasks, compare named bids, review submitted work, and confirm the point transfer. Executors browse published tasks, apply, and submit a result note with an optional link. The points screen separates total, available, and reserved balances. [Interface specification](docs/interface-spec.md) documents the visual system.

### Local demo

Run `./scripts/demo.sh` from the repository root. It starts PostgreSQL with Docker Compose on local port `55440`, creates and migrates an isolated `ssubench_demo` database, loads sample data, and serves the interface at `http://localhost:8080`. The script requires Docker, Go, and the `migrate` CLI. Set `POSTGRES_HOST_PORT` if port `55440` is occupied. It seeds a fresh demo database once; rerunning the script preserves changes you made during the walkthrough.

| Role | Email | Password |
| --- | --- | --- |
| Customer | `demo.customer@ssubench.local` | `DemoPass123` |
| Executor | `demo.executor@ssubench.local` | `DemoPass123` |
| Applicant | `demo.applicant@ssubench.local` | `DemoPass123` |

These credentials are only for the local demo. The customer starts with a draft, a published task with a pending bid, a task in progress, work awaiting confirmation, and a paid task. To try the full path, edit and publish the draft as the customer, apply as an executor, choose the bid as the customer, submit work as the executor, and confirm as the customer. Balances and statuses are demonstration data with no cash value.

![Customer work overview](docs/screenshots/customer-work.jpg)

![Customer reviewing a result](docs/screenshots/work-review.jpg)

![Executor work overview](docs/screenshots/executor-work.jpg)

![Executor submitting work](docs/screenshots/executor-submit.jpg)

![Executor work on mobile](docs/screenshots/mobile-work.jpg)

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
| `web/static` | Browser interface embedded in the Go binary |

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

The interface and API are available at `http://localhost:8080`. Open the URL in a browser to use the customer and executor screens. `.env.example` contains local development values. Set a new, private `JWT_SECRET` before running anywhere beyond a local demo. `make docker-down` stops the database container; its volume persists.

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
| Profiles and accounts | `GET /users/me`, `PATCH /users/me`, `GET /users`, `PATCH /users/{id}/block`, `PATCH /users/{id}/unblock` | Signed-in user; listing and blocking require admin |
| Tasks | `GET /tasks`, `GET /tasks/{id}`, `POST /tasks`, `PATCH /tasks/{id}`, `/publish`, `/cancel`, `/complete`, `/confirm` | Signed-in user; mutations require the relevant role and ownership |
| Bids | `GET /tasks/{id}/bids`, `POST /tasks/{id}/bids`, `PATCH /tasks/{id}/bids/{bid_id}/accept` | Signed-in user; bid creation requires executor, acceptance requires owner |
| My work | `GET /tasks/mine`, `GET /tasks/mine/summary`, `GET /bids/me` | Signed-in user; bids require executor |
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

They cover the complete HTTP workflow, work filters and draft editing, reward reservation, access rules, blocked accounts, concurrent bid selection, and exactly-once payment. GitHub Actions starts PostgreSQL, applies migrations, checks formatting, and runs the tests. See [CONTRIBUTING.md](CONTRIBUTING.md) for the contribution workflow.

## Roadmap

- Reproducible hosted demo with sample accounts and seed data.
- Clearer error handling and migration testing against supported PostgreSQL versions.
- User feedback on the core workflow before adding search, notifications, or more complex marketplace features.

## License

[MIT](LICENSE)
