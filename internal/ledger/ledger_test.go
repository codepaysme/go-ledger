package ledger

import (
	"sync"
	"testing"
)

func TestCreateAccount(t *testing.T) {
	l := NewLedger()

	acc, err := l.CreateAccount("alice", "Alice", "INR")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if acc.ID != "alice" || acc.Currency != "INR" {
		t.Fatalf("unexpected account returned: %+v", acc)
	}

	if _, err := l.CreateAccount("alice", "Alice Clone", "INR"); err == nil {
		t.Fatal("expected error for duplicate account ID, got nil")
	}
}

func TestRecordTransactionAndBalance(t *testing.T) {
	l := NewLedger()
	_, _ = l.CreateAccount("bank", "Bank", "INR")
	_, _ = l.CreateAccount("alice", "Alice", "INR")
	_, _ = l.CreateAccount("bob", "Bob", "INR")

	_, err := l.RecordTransaction("tx-1", "Deposit", []Entry{
		{AccountID: "bank", Amount: -100000},
		{AccountID: "alice", Amount: 100000},
	})
	if err != nil {
		t.Fatalf("expected valid tx to succeed, got %v", err)
	}

	_, err = l.RecordTransaction("tx-2", "Bad transfer", []Entry{
		{AccountID: "alice", Amount: -500},
		{AccountID: "bob", Amount: 600},
	})
	if err == nil {
		t.Fatal("expected error for unbalanced transaction, got nil")
	}

	aliceBal, err := l.GetBalance("alice")
	if err != nil {
		t.Fatalf("unexpected error getting balance: %v", err)
	}
	if aliceBal != 100000 {
		t.Fatalf("expected alice balance 100000, got %d", aliceBal)
	}
}

func TestCurrencyMismatch(t *testing.T) {
	l := NewLedger()
	_, _ = l.CreateAccount("alice", "Alice", "INR")
	_, _ = l.CreateAccount("charlie", "Charlie", "USD")

	_, err := l.RecordTransaction("tx-fx", "Invalid cross-currency", []Entry{
		{AccountID: "alice", Amount: -1000},
		{AccountID: "charlie", Amount: 1000},
	})
	if err == nil {
		t.Fatal("expected error for currency mismatch, got nil")
	}
}

func TestConcurrentTransactions(t *testing.T) {
	l := NewLedger()
	_, _ = l.CreateAccount("sender", "Sender", "INR")
	_, _ = l.CreateAccount("receiver", "Receiver", "INR")

	const numTx = 100
	var wg sync.WaitGroup
	wg.Add(numTx)

	for i := 0; i < numTx; i++ {
		go func(n int) {
			defer wg.Done()
			_, err := l.RecordTransaction(
				"tx-"+string(rune('0'+n)),
				"Concurrent transfer",
				[]Entry{
					{AccountID: "sender", Amount: -100},
					{AccountID: "receiver", Amount: 100},
				},
			)
			if err != nil {
				t.Errorf("concurrent tx failed: %v", err)
			}
		}(i)
	}
	wg.Wait()

	senderBal, _ := l.GetBalance("sender")
	receiverBal, _ := l.GetBalance("receiver")

	if senderBal != -10000 || receiverBal != 10000 {
		t.Fatalf("expected -10000 / 10000, got %d / %d", senderBal, receiverBal)
	}
}