package main

import (
	"encoding/json"
	"go-ledger/internal/ledger"
	"log"
	"net/http"
)

type Server struct {
	ledger *ledger.Ledger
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

	acc, err := s.ledger.CreateAccount(req.ID, req.Name, req.Currency)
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

	tx, err := s.ledger.RecordTransaction(req.ID, req.Description, req.Entries)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tx)
}

func (s *Server) handleGetBalance(w http.ResponseWriter, r *http.Request) {
	accountID := r.PathValue("id")

	balance, err := s.ledger.GetBalance(accountID)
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

func main() {
	srv := &Server{ledger: ledger.NewLedger()}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /accounts", srv.handleCreateAccount)
	mux.HandleFunc("POST /transactions", srv.handleRecordTransaction)
	mux.HandleFunc("GET /accounts/{id}/balance", srv.handleGetBalance)

	log.Println("Ledger API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
