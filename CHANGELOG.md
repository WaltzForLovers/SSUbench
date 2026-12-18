# Changelog

SSUbench follows [Semantic Versioning](https://semver.org/) from `1.0.0` onward. Versions below `1.0.0` may change the API. Preliminary releases use `alpha` for incomplete workflows and `beta` for feature-complete versions awaiting wider testing.

## [0.1.0-alpha.1] - 2026-12-18

First tagged backend preview. No browser interface or hosted demo is included.

### Added

- Registration and sign-in for customers and executors, with JWT authentication and bcrypt password hashes.
- Task lifecycle, bids, virtual point balances, payment history, and admin account blocking.
- PostgreSQL migrations, OpenAPI specification, local Docker configuration, and GitHub Actions tests.
- HTTP and database integration tests for the core workflow, access rules, and concurrent payment and bid acceptance.

### Changed

- Separated work marked ready from customer confirmation and payment.
- Made payment and bid acceptance transactional, with database constraints against duplicate records.
- Restricted draft and bid visibility; blocked users lose access with existing tokens.
- Standardized JSON field names, empty lists, and authorization errors.

### Known limitations

- API only; no web client, hosted demo, notifications, dispute flow, or refunds.
- Virtual points are for demonstration and cannot be purchased or redeemed.
- Admin accounts require manual provisioning; public registration supports customers and executors.

[0.1.0-alpha.1]: https://github.com/WaltzForLovers/_SSUbench/tree/v0.1.0-alpha.1
