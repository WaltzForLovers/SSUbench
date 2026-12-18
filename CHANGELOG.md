# Changelog

SSUbench uses numeric version tags during development. Versions below `1.0.0` may change the API. Prerelease labels can be introduced when a release candidate is ready for broader testing.

## [0.0.3] - 2026-12-19

Demo and workflow polish.

### Added

- Server-side filters and exact counts for My Work.
- Draft editing with ownership, status, and field validation.
- Reproducible local demo with three accounts and tasks in multiple states.
- Interface screenshots and instructions for walking through the demo.

### Changed

- Improved form errors and list pagination behavior.

## [0.0.2] - 2026-12-18

Local browser workflow for customers and executors.

### Added

- Embedded responsive interface with task, bid, result, profile, and points screens.
- Display names for users; result note and optional URL when work is submitted.
- Atomic reward reservation when a bid is accepted, with available and reserved balances.
- Post-delivery payment from the reserved amount, and paginated lists.
- Tests for concurrent reservations and the complete HTTP workflow; browser script syntax check in CI.

### Known limitations

- No hosted demo, notifications, dispute flow, refunds, or real payments.
- Account roles are fixed after registration; admin provisioning remains manual.

## [0.0.1] - 2026-12-18

First tagged development snapshot. No browser interface or hosted demo is included.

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

[0.0.1]: https://github.com/WaltzForLovers/_SSUbench/tree/v0.0.1

[0.0.2]: https://github.com/WaltzForLovers/_SSUbench/tree/v0.0.2

[0.0.3]: https://github.com/WaltzForLovers/_SSUbench/tree/v0.0.3
