# Contributing

Issues and pull requests are welcome. Keep changes focused and explain the user-visible behavior and any database migration.

## Local checks

1. Use the Go version in `go.mod` and run `gofmt` on changed Go files.
2. Run `go test ./...` for unit tests.
3. For integration tests, create a dedicated PostgreSQL database, apply `migrations/`, set `SSUBENCH_TEST_DSN`, and run `go test ./...` again. Tests insert records and must not run against production data.
4. Run `git diff --check` and update `docs/openapi.yaml` and `CHANGELOG.md` when behavior changes.

Add new database changes as numbered up and down migrations. Do not edit a migration that has already appeared in a tagged release. Keep secrets out of commits; use `.env.example` for names and sample values.

## Versioning

Development milestones use `vMAJOR.MINOR.PATCH-alpha.N`, then `beta.N`, then a stable tag. See [CHANGELOG.md](CHANGELOG.md) for what each version contains. A release tag must point to a commit that passes CI and whose changelog, README version, and `--version` output agree.
