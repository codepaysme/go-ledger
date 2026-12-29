/*

container that holds all our accounts and transactions in memory
and the first function to add accounts safely.

*/

package ledger

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type Ledger struct {
	mu           sync.RWMutex
	accounts     map[string]Account
	transactions []Transaction
	txByID       map[string]Transaction
}

func NewLedger() *Ledger {
	return &Ledger{
		accounts:     make(map[string]Account),
		transactions: []Transaction{},
		txByID:       make(map[string]Transaction),
	}
}

func (l *Ledger) CreateAccount(id, name, currency string) (Account, error) {
	if id == "" {
		return Account{}, errors.New("account ID cannot be empty")
	}
	if name == "" {
		return Account{}, errors.New("account name cannot be empty")
	}
	if currency == "" {
		return Account{}, errors.New("currency cannot be empty")
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if _, exists := l.accounts[id]; exists {
		return Account{}, fmt.Errorf("account with ID %q already exists", id)
	}

	acc := Account{
		ID:       id,
		Name:     name,
		Currency: currency,
	}
	l.accounts[id] = acc

	return acc, nil
}

func (l *Ledger) RecordTransaction(id, description string, entries []Entry) (Transaction, error) {
	if id == "" {
		return Transaction{}, errors.New("transaction ID cannot be empty")
	}
	if len(entries) < 2 {
		return Transaction{}, errors.New("a transaction must have at least 2 entries")
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// idempotency check
	if existingTx, exists := l.txByID[id]; exists {
		return existingTx, nil
	}
	var sum int64
	var expectedCurrency string

	for i, entry := range entries {
		if entry.Amount == 0 {
			return Transaction{}, fmt.Errorf("entry %d amount cannot be zero", i)
		}

		acc, exists := l.accounts[entry.AccountID]
		if !exists {
			return Transaction{}, fmt.Errorf("account %q does not exist", entry.AccountID)
		}

		if i == 0 {
			expectedCurrency = acc.Currency
		} else if acc.Currency != expectedCurrency {
			return Transaction{}, fmt.Errorf("currency mismatch: expected %s, got %s", expectedCurrency, acc.Currency)
		}

		sum += entry.Amount
	}

	if sum != 0 {
		return Transaction{}, fmt.Errorf("transaction is unbalanced: sum of entries is %d, must be 0", sum)
	}

	entriesCopy := make([]Entry, len(entries))
	copy(entriesCopy, entries)

	tx := Transaction{
		ID:          id,
		Description: description,
		Entries:     entriesCopy,
		CreatedAt:   time.Now(),
	}
	l.transactions = append(l.transactions, tx)
	l.txByID[id] = tx
	return tx, nil
}

func (l *Ledger) GetBalance(accountID string) (int64, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if _, exists := l.accounts[accountID]; !exists {
		return 0, fmt.Errorf("account %q does not exist", accountID)
	}

	var balance int64
	for _, tx := range l.transactions {
		for _, entry := range tx.Entries {
			if entry.AccountID == accountID {
				balance += entry.Amount
			}
		}
	}

	return balance, nil
}
