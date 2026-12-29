# go-ledger

A distributed, double-entry ledger system built with Go, PostgreSQL, Docker Compose, and Nginx. Designed for strong consistency under concurrent load, horizontal API scaling, and reduced hot-account row-lock contention.

## Architecture

![go-ledger architecture](assets/architecture.png)

## Key Features

- **Double-Entry Accounting:** Every transaction enforces a zero-sum invariant across at least two entries.
- **Deadlock Prevention:** Accounts are sorted before acquiring `SELECT ... FOR UPDATE` row locks, ensuring consistent lock ordering across concurrent requests.
- **Idempotency:** Duplicate transaction IDs are safely ignored (`ON CONFLICT (id) DO NOTHING`) and return the original committed transaction.
- **Currency & Balance Validation:** Prevents mixed-currency entries and overdrafts (unless `allow_negative = TRUE` is explicitly enabled on system accounts).
- **Hot-Account Sharding:** Splits the system `bank` account into **16 shard rows** (`bank-shard-0` to `bank-shard-15`) to distribute concurrent deposit write locks across independent rows, with aggregated reads via `SUM(balance)`.
- **Reconciliation Engine:** Verifies both the global zero-sum invariant across `entries` and that cached account balances match the calculated sum of historical entries.

## Quick Start

### 1. Start the distributed stack
```powershell
docker compose up -d --build