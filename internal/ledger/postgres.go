package ledger

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresLedger struct {
	pool *pgxpool.Pool
}

type ReconciliationReport struct {
	GlobalEntrySum int64    `json:"global_entry_sum"`
	IsBalanced     bool     `json:"is_balanced"`
	Mismatches     []string `json:"mismatches"`
}

func NewPostgresLedger(pool *pgxpool.Pool) *PostgresLedger {
	return &PostgresLedger{pool: pool}
}

const SystemBankShards = 16

// PickBankShard returns a random system bank shard ID to spread row-lock contention.
func PickBankShard() string {
	return fmt.Sprintf("bank-shard-%d", rand.IntN(SystemBankShards))
}

func (p *PostgresLedger) CreateAccount(ctx context.Context, id, name, currency string) (Account, error) {
	if id == "" || name == "" || currency == "" {
		return Account{}, errors.New("id, name, and currency cannot be empty")
	}

	_, err := p.pool.Exec(ctx,
		`INSERT INTO accounts (id, name, currency) VALUES ($1, $2, $3)`,
		id, name, currency,
	)
	if err != nil {
		return Account{}, fmt.Errorf("create account failed: %w", err)
	}

	return Account{ID: id, Name: name, Currency: currency}, nil
}

func (p *PostgresLedger) RecordTransaction(ctx context.Context, id, description string, entries []Entry) (Transaction, error) {
	if id == "" {
		return Transaction{}, errors.New("transaction ID cannot be empty")
	}
	if len(entries) < 2 {
		return Transaction{}, errors.New("a transaction must have at least 2 entries")
	}
	var sum int64
	accountIDSet := make(map[string]struct{}, len(entries))
	for i, e := range entries {
		if e.Amount == 0 {
			return Transaction{}, fmt.Errorf("entry %d amount cannot be zero", i)
		}
		sum += e.Amount
		accountIDSet[e.AccountID] = struct{}{}
	}
	if sum != 0 {
		return Transaction{}, fmt.Errorf("transaction is unbalanced: sum is %d, must be 0", sum)
	}
	accountIDs := make([]string, 0, len(accountIDSet))
	for accID := range accountIDSet {
		accountIDs = append(accountIDs, accID)
	}
	sort.Strings(accountIDs)

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var createdAt time.Time
	err = tx.QueryRow(ctx,
		`INSERT INTO transactions (id, description)
		 VALUES ($1, $2)
		 ON CONFLICT (id) DO NOTHING
		 RETURNING created_at`,
		id, description,
	).Scan(&createdAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return p.getTransactionByID(ctx, tx, id)
	}
	if err != nil {
		return Transaction{}, fmt.Errorf("insert transaction: %w", err)
	}

	var expectedCurrency string
	accountBalances := make(map[string]int64, len(accountIDs))
	allowNegative := make(map[string]bool, len(accountIDs))

	for i, accID := range accountIDs {
		var currency string
		var balance int64
		var canGoNeg bool
		err = tx.QueryRow(ctx,
			`SELECT currency, balance, allow_negative FROM accounts WHERE id = $1 FOR UPDATE`,
			accID,
		).Scan(&currency, &balance, &canGoNeg)
		if err != nil {
			return Transaction{}, fmt.Errorf("account %q not found: %w", accID, err)
		}
		if i == 0 {
			expectedCurrency = currency
		} else if currency != expectedCurrency {
			return Transaction{}, fmt.Errorf("currency mismatch: expected %s, got %s", expectedCurrency, currency)
		}
		accountBalances[accID] = balance
		allowNegative[accID] = canGoNeg
	}
	deltas := make(map[string]int64, len(accountIDs))
	for _, e := range entries {
		deltas[e.AccountID] += e.Amount
	}
	for accID, delta := range deltas {
		newBal := accountBalances[accID] + delta
		if !allowNegative[accID] && newBal < 0 {
			return Transaction{}, fmt.Errorf("insufficient funds in account %q: balance %d, attempted delta %d", accID, accountBalances[accID], delta)
		}
	}

	for _, e := range entries {
		_, err = tx.Exec(ctx,
			`INSERT INTO entries (transaction_id, account_id, amount) VALUES ($1, $2, $3)`,
			id, e.AccountID, e.Amount,
		)
		if err != nil {
			return Transaction{}, fmt.Errorf("insert entry: %w", err)
		}

		_, err = tx.Exec(ctx,
			`UPDATE accounts SET balance = balance + $1 WHERE id = $2`,
			e.Amount, e.AccountID,
		)
		if err != nil {
			return Transaction{}, fmt.Errorf("update balance: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return Transaction{}, fmt.Errorf("commit tx: %w", err)
	}

	entriesCopy := make([]Entry, len(entries))
	copy(entriesCopy, entries)

	return Transaction{
		ID:          id,
		Description: description,
		Entries:     entriesCopy,
		CreatedAt:   createdAt,
	}, nil
}

func (p *PostgresLedger) GetBalance(ctx context.Context, accountID string) (int64, error) {
	var balance int64
	err := p.pool.QueryRow(ctx,
		`SELECT balance FROM accounts WHERE id = $1`,
		accountID,
	).Scan(&balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("account %q does not exist", accountID)
	}
	if err != nil {
		return 0, fmt.Errorf("get balance: %w", err)
	}
	return balance, nil
}

// GetSystemBankBalance returns the combined balance across all bank shards.
func (p *PostgresLedger) GetSystemBankBalance(ctx context.Context) (int64, error) {
	var total int64
	err := p.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(balance), 0) FROM accounts WHERE id LIKE 'bank-shard-%'`,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("get system bank balance: %w", err)
	}
	return total, nil
}

func (p *PostgresLedger) getTransactionByID(ctx context.Context, tx pgx.Tx, id string) (Transaction, error) {
	var res Transaction
	err := tx.QueryRow(ctx,
		`SELECT id, description, created_at FROM transactions WHERE id = $1`,
		id,
	).Scan(&res.ID, &res.Description, &res.CreatedAt)
	if err != nil {
		return Transaction{}, err
	}

	rows, err := tx.Query(ctx,
		`SELECT account_id, amount FROM entries WHERE transaction_id = $1`,
		id,
	)
	if err != nil {
		return Transaction{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.AccountID, &e.Amount); err != nil {
			return Transaction{}, err
		}
		res.Entries = append(res.Entries, e)
	}
	return res, rows.Err()
}

func (p *PostgresLedger) Reconcile(ctx context.Context) (ReconciliationReport, error) {
	var report ReconciliationReport

	err := p.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM entries`,
	).Scan(&report.GlobalEntrySum)
	if err != nil {
		return report, fmt.Errorf("global sum check: %w", err)
	}

	rows, err := p.pool.Query(ctx, `
		SELECT a.id, a.balance, COALESCE(SUM(e.amount), 0) AS calculated
		FROM accounts a
		LEFT JOIN entries e ON e.account_id = a.id
		GROUP BY a.id, a.balance
		HAVING a.balance <> COALESCE(SUM(e.amount), 0)
	`)
	if err != nil {
		return report, fmt.Errorf("mismatch check: %w", err)
	}
	defer rows.Close()

	report.Mismatches = []string{}
	for rows.Next() {
		var id string
		var cached, calculated int64
		if err := rows.Scan(&id, &cached, &calculated); err != nil {
			return report, err
		}
		report.Mismatches = append(report.Mismatches,
			fmt.Sprintf("account %s: cached=%d calculated=%d", id, cached, calculated),
		)
	}
	if err := rows.Err(); err != nil {
		return report, err
	}

	report.IsBalanced = report.GlobalEntrySum == 0 && len(report.Mismatches) == 0
	return report, nil
}
