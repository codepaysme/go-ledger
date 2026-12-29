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


## Load Test Results

Measured with 20 concurrent workers executing 200 transfers against the API:

| Setup | Elapsed | Throughput | Failed |
| :--- | :--- | :--- | :--- |
| Single Go API instance | 708 ms | 282.64 TPS | 0 |
| 2 Go API instances + Nginx LB | 462 ms (**−34.7%**) | **433.07 TPS (+53.2%)** | 0 |

Scaling horizontally to 2 stateless API replicas behind Nginx improved throughput by **~53.2%** and cut total elapsed time by **~34.7%** with zero failed requests.

Reconciliation after load testing: `global_entry_sum: 0`, `is_balanced: true`, `mismatches: []`.