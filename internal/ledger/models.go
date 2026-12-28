package ledger

import "time"

type Account struct {
	ID string
	Name string
	Currency string
}

type Entry struct{
	AccountID string
	Amount int64
}

type Transaction struct{
	ID string
	Description string
	Entries []Entry
	CreatedAt time.Time 
}