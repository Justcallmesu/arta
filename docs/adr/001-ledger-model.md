# 001. Ledger model with accounts

Status: Accepted
Date: 2026-12-07

## Context

arta is a wallet service (IDR only). Money moves between users and also in and out of the system:

- a top-up moves money from a payment provider (e.g. Midtrans) into a user's wallet
- a transfer moves money from one user to another (Alice sends Rp30.000 to Bob)
- a fee moves money from a user to the platform

We need a model that records every movement, can show each wallet's balance, and lets the database enforce integrity, so the ledger can't reference money that came from nowhere.

## Decision

Everything that holds money is an **account**, and every movement of money is a **transaction** between two accounts.

```
accounts
  id          uuid PK
  owner_type  'user' | 'system'
  user_id     uuid NULL, FK -> users   (set only when owner_type = 'user')
  name        text                     (e.g. 'midtrans', 'admin fee')
  balance     bigint

transactions
  id                 uuid PK
  transfer_id        uuid               (shared by all rows of one operation)
  source_account_id  uuid FK -> accounts
  target_account_id  uuid FK -> accounts
  amount             bigint
```

Examples:

| Operation           | Rows                                                                 |
|---------------------|----------------------------------------------------------------------|
| Top-up Rp50.000     | midtrans → alice (50000)                                             |
| Transfer Rp30.000   | alice → bob (30000)                                                  |
| Transfer with a fee | alice → bob (30000) + alice → admin fee (1000), same `transfer_id`   |

Rules:

1. **Amounts are integers** (`bigint`, in rupiah). No floats, because floating-point maths loses money to rounding.
2. **One operation = one DB transaction.** All rows of an operation (e.g. a transfer + its fee) are written in a single database transaction and share one `transfer_id`. Either all of them are saved or none.
3. **System accounts may go negative.** The `midtrans` account goes negative on every top-up. Its negative balance is the money the provider owes us.
4. **The sum of all balances is always 0.** Money is only moved, never created, so every rupiah in a wallet is matched by a negative balance on a system account. This invariant is used for reconciliation.

The direction of a transaction (in/out) is not stored: it is derived from the viewer. If you are the source it is outgoing, if you are the target it is incoming.

## Alternatives considered

**Balance column on `users`, transaction log with a user source and target.**
Rejected. Top-ups have no user as the source, and the platform's fee income and the provider's money need balances too. They are not users, so they don't fit.

**Polymorphic `source_type` + `source_id`** (pointing to either a user or a provider).
Rejected. A foreign key can point to only one table, so the database can't validate `source_id`. An INSERT with an ID that doesn't exist is saved silently, and the ledger loses referential integrity. With accounts, every source and target is a real foreign key.

**`DECIMAL` / `NUMERIC` amounts.**
Rejected for now. `DECIMAL` is exact too, but rupiah has no fractional unit in practice, so an integer already holds every amount exactly. Go has no built-in decimal type: a `NUMERIC` column needs a third-party library, or it gets scanned into `float64` and loses precision. `bigint` maps directly to `int64`. If multi-currency is added later, amounts stay integers in each currency's smallest unit (e.g. cents for USD).

**Storing the direction (`in`/`out`) on each row.**
Rejected. It can be derived from source/target, and a stored copy can disagree with them.

## Consequences

Positive:

- Every money movement is protected by foreign keys. Invalid sources/targets are rejected by the database.
- Users, providers and the platform are handled by one model, so a new system account (e.g. a new payment provider) is a new row, not a schema change.
- Reconciliation is a single query: `SUM(balance)` over all accounts must be 0.

Negative / costs:

- System accounts (`midtrans`, `admin fee`) must exist before the first top-up or fee, so they must be seeded.
- One operation can produce several rows, so writes must always go through a DB transaction.
- Concurrent transfers from the same account can double-spend unless the balance check and update are locked. This needs its own decision (row locking, idempotency keys).

Open questions (future ADRs):

- Is `balance` a cached column kept in sync with the transactions, or always computed from them?
- How are duplicate requests detected (idempotency key storage)?
- Which locking strategy prevents double-spending?
