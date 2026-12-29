package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

const (
	baseURL       = "http://localhost:8080"
	numWorkers    = 20
	numTransfers  = 200
	transferPaise = 100
)

var client = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
	},
}

func postJSON(path string, payload any) (int, string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, "", err
	}
	resp, err := client.Post(baseURL+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(respBody), nil
}

func getBalance(accountID string) (int64, error) {
	resp, err := client.Get(fmt.Sprintf("%s/accounts/%s/balance", baseURL, accountID))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var res struct {
		Balance int64 `json:"balance"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return 0, err
	}
	return res.Balance, nil
}

func main() {
	runID := time.Now().UnixNano()
	accA := fmt.Sprintf("load-a-%d", runID)
	accB := fmt.Sprintf("load-b-%d", runID)

	for _, id := range []string{accA, accB} {
		code, body, err := postJSON("/accounts", map[string]string{
			"id":       id,
			"name":     id,
			"currency": "INR",
		})
		if err != nil || code != http.StatusCreated {
			log.Fatalf("failed to create %s: status=%d err=%v body=%s", id, code, err, body)
		}
	}

	for i, acc := range []string{accA, accB} {
		code, body, err := postJSON("/transactions", map[string]any{
			"id":          fmt.Sprintf("seed-%d-%d", runID, i),
			"description": "Load test seed",
			"entries": []map[string]any{
				{"AccountID": "bank", "Amount": -100000},
				{"AccountID": acc, "Amount": 100000},
			},
		})
		if err != nil || code != http.StatusCreated {
			log.Fatalf("failed to seed %s: status=%d err=%v body=%s", acc, code, err, body)
		}
	}
	jobs := make(chan int, numTransfers)
	for i := 0; i < numTransfers; i++ {
		jobs <- i
	}
	close(jobs)

	var succeeded, failed atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				from, to := accA, accB
				if i%2 == 1 {
					from, to = accB, accA //reverse direction to stress test deadlock prevention
				}
				code, _, err := postJSON("/transactions", map[string]any{
					"id":          fmt.Sprintf("lt-%d-%d", runID, i),
					"description": "Load test transfer",
					"entries": []map[string]any{
						{"AccountID": from, "Amount": -transferPaise},
						{"AccountID": to, "Amount": transferPaise},
					},
				})
				if err == nil && code == http.StatusCreated {
					succeeded.Add(1)
				} else {
					failed.Add(1)
				}
			}
		}()
	}

	wg.Wait()
	elapsed := time.Since(start)

	balA, err := getBalance(accA)
	if err != nil {
		log.Fatalf("failed to get balance A: %v", err)
	}
	balB, err := getBalance(accB)
	if err != nil {
		log.Fatalf("failed to get balance B: %v", err)
	}

	fmt.Printf("=== Load Test Results ===\n")
	fmt.Printf("Workers:    %d\n", numWorkers)
	fmt.Printf("Transfers:  %d succeeded, %d failed\n", succeeded.Load(), failed.Load())
	fmt.Printf("Elapsed:    %v\n", elapsed.Round(time.Millisecond))
	fmt.Printf("Throughput: %.2f TPS\n", float64(succeeded.Load())/elapsed.Seconds())
	fmt.Printf("Balance A:  %d paise\n", balA)
	fmt.Printf("Balance B:  %d paise\n", balB)
	fmt.Printf("Total A+B:  %d paise (expected 200000)\n", balA+balB)
}
