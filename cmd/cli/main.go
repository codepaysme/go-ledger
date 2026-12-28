package main

import (
	"fmt"
	"log"
	"go-ledger/internal/ledger"
)

func formatINR(paise int64) string {
	return fmt.Sprintf("₹%.2f", float64(paise)/100)
}

func main() {
	l := ledger.NewLedger()

	accounts := []struct {
		id, name, currency string
	}{
		{"bank", "System Bank", "INR"},
		{"alice", "Alice", "INR"},
		{"bob", "Bob", "INR"},
	}

	for _, a := range accounts {
		if _, err := l.CreateAccount(a.id, a.name, a.currency); err != nil {
			log.Fatalf("failed to create account %s: %v", a.id, err)
		}
	}

	_, err := l.RecordTransaction("tx-1", "Initial deposit", []ledger.Entry{
		{AccountID: "bank", Amount: -100000},
		{AccountID: "alice", Amount: 100000},
	})
	if err != nil {
		log.Fatalf("tx-1 failed: %v", err)
	}


	_, err = l.RecordTransaction("tx-2", "Lunch split", []ledger.Entry{
		{AccountID: "alice", Amount: -25000},
		{AccountID: "bob", Amount: 25000},
	})
	if err != nil {
		log.Fatalf("tx-2 failed: %v", err)
	}


	_, err = l.RecordTransaction("tx-3", "Sneaky unbalanced tx", []ledger.Entry{
		{AccountID: "alice", Amount: -10000},
		{AccountID: "bob", Amount: 15000},
	})
	if err != nil {
		fmt.Printf("Expected error caught for tx-3: %v\n\n", err)
	}


	for _, a := range accounts {
		bal, err := l.GetBalance(a.id)
		if err != nil {
			log.Fatalf("failed to get balance for %s: %v", a.id, err)
		}
		fmt.Printf("%s (%s): %s\n", a.name, a.id, formatINR(bal))
	}
}