/*

container that holds all our accounts and transactions in memory
and the first function to add accounts safely.

*/

package ledger
import "errors"
import "fmt"
import "sync"

type Ledger struct{
	mu sync.RWMutex
	accounts map[string]Account
	transactions []Transaction
}

func NewLedger() *Ledger{
	return &Ledger{
		accounts : make(map[string]Account),
		transactions : []Transaction{},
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