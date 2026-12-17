# Product rules

SSUbench is a small marketplace for tasks paid with virtual points. Points have no cash value. A customer posts a task, an executor applies, the customer selects one executor, and the customer pays after accepting the work.

## Roles and access

| Action | Customer | Executor | Admin |
| --- | --- | --- | --- |
| Create and manage own tasks | Yes | No | No |
| Apply to published tasks | No | Yes | No |
| Mark assigned work ready | No | Yes | No |
| Accept work and pay | Task owner | No | No |
| Block and unblock accounts | No | No | Yes |

An account can have one role. Registration offers customer and executor; admin accounts are provisioned outside the public API. A blocked account cannot use authenticated endpoints, including with a previously issued token. The customer's own draft tasks are private. Published tasks are visible to signed-in users. The task owner can see every bid on that task; an executor can see their own bids. Payment history is visible only to the payer and payee. Admin management does not grant access to task or payment operations.

## Task states

| From | Action and actor | To | Effects |
| --- | --- | --- | --- |
| New | Create, customer | `draft` | No bids |
| `draft` | Publish, owner | `published` | Accepts bids |
| `draft` or `published` | Cancel, owner | `cancelled` | No payment |
| `published` | Accept one pending bid, owner | `in_progress` | Assign executor; reject other pending bids |
| `in_progress` | Mark ready, assigned executor | `awaiting_confirmation` | Wait for customer decision |
| `awaiting_confirmation` | Confirm, owner | `paid` | Transfer reward exactly once and record payment |

`cancelled` and `paid` are terminal. An in-progress task cannot be cancelled through the current API. Revisions, disputes, and refunds are outside the first release. A repeated state transition returns a conflict and has no financial effect.

## Point ledger invariants

- Balances never become negative.
- A task has at most one accepted bid and at most one payment.
- Payment amount equals the task reward at confirmation.
- Debit, credit, payment record, and transition to `paid` commit together or all roll back.
- Concurrent requests cannot select two executors, spend the same points twice, or confirm one task twice.

## Release scope

The first release covers registration, sign-in, task listing and management, bids, selection, completion, confirmation, balances, and payment history. A usable interface and a reproducible demo complete the release. Search, messaging, ratings, real money, refunds, and disputes can follow after the core flow is stable.
