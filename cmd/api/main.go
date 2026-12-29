package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"go-ledger/internal/ledger"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	ledger *ledger.PostgresLedger
}

func (s *Server) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Currency string `json:"currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	acc, err := s.ledger.CreateAccount(r.Context(), req.ID, req.Name, req.Currency)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(acc)
}

func (s *Server) handleRecordTransaction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID          string         `json:"id"`
		Description string         `json:"description"`
		Entries     []ledger.Entry `json:"entries"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	tx, err := s.ledger.RecordTransaction(r.Context(), req.ID, req.Description, req.Entries)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tx)
}

func (s *Server) handleDeposit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID          string `json:"id"`
		AccountID   string `json:"account_id"`
		Amount      int64  `json:"amount"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if req.Amount <= 0 {
		http.Error(w, "amount must be positive", http.StatusBadRequest)
		return
	}
	if req.Description == "" {
		req.Description = "Deposit"
	}

	shardID := ledger.PickBankShard()
	entries := []ledger.Entry{
		{AccountID: shardID, Amount: -req.Amount},
		{AccountID: req.AccountID, Amount: req.Amount},
	}

	tx, err := s.ledger.RecordTransaction(r.Context(), req.ID, req.Description, entries)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tx)
}

func (s *Server) handleGetBankBalance(w http.ResponseWriter, r *http.Request) {
	total, err := s.ledger.GetSystemBankBalance(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"account_group": "bank-shard-*",
		"shards":        ledger.SystemBankShards,
		"total_balance": total,
	})
}

func (s *Server) handleGetBalance(w http.ResponseWriter, r *http.Request) {
	accountID := r.PathValue("id")

	balance, err := s.ledger.GetBalance(r.Context(), accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"account_id": accountID,
		"balance":    balance,
	})
}

func (s *Server) handleReconcile(w http.ResponseWriter, r *http.Request) {
	report, err := s.ledger.Reconcile(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if !report.IsBalanced {
		w.WriteHeader(http.StatusConflict)
	}
	json.NewEncoder(w).Encode(report)
}

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://ledger:secret@localhost:5433/ledger_db?sslmode=disable"
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("unable to create connection pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("unable to connect to postgres: %v", err)
	}
	log.Println("Connected to PostgreSQL")

	srv := &Server{ledger: ledger.NewPostgresLedger(pool)}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /accounts", srv.handleCreateAccount)
	mux.HandleFunc("POST /transactions", srv.handleRecordTransaction)
	mux.HandleFunc("GET /accounts/{id}/balance", srv.handleGetBalance)
	mux.HandleFunc("POST /deposits", srv.handleDeposit)
	mux.HandleFunc("GET /accounts/bank/total", srv.handleGetBankBalance)
	mux.HandleFunc("GET /reconcile", srv.handleReconcile)

	log.Println("Ledger API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
