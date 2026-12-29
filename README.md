# go-ledger

A double-entry ledger and wallet API built in Go and PostgreSQL, focused on financial correctness, concurrency safety, and high-throughput performance.

## Features

- **Double-entry accounting:** Append-only `entries` table with zero-sum transaction validation.
- **Exact integer money math:** All amounts stored and calculated as `int64` (paise) to avoid floating-point rounding errors.
- **Deadlock-free concurrency:** Accounts are locked using `SELECT ... FOR UPDATE` in sorted ID order inside ACID database transactions.
- **Idempotency:** Duplicate transaction IDs safely return the original transaction using `ON CONFLICT (id) DO NOTHING`.
- **O(1) balance reads:** Cached `balance` column on `accounts`, updated atomically in the same transaction as entries.
- **Overdraft protection:** `allow_negative` flag prevents user wallets from dropping below `0` while allowing system accounts to fund deposits.
- **Reconciliation:** `GET /reconcile` verifies global zero-sum integrity and checks for any drift between cached balances and summed entries.

## Benchmark

Tested locally against a single Dockerized PostgreSQL 16 instance (`cmd/loadtest/main.go`):
- **Workers:** 20 concurrent goroutines
- **Workload:** 200 bidirectional transfers (`A -> B` and `B -> A`)
- **Result:** 200 succeeded, 0 failed, 0 deadlocks (~282.64 TPS in 708ms)
- **Conservation check:** `Total A+B = 200000 paise` (expected `200000`)

## Quick Start

1. Start PostgreSQL:
   ```powershell
   docker compose up -d