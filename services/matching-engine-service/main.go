package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

// Global application context and Redis client instance
var ctx = context.Background()
var rdb *redis.Client

// BidRequest mirrors the JSON payload sent by your front-end client interface
type BidRequest struct {
	MarketID  string  `json:"market_id"`
	UserID    string  `json:"user_id"`
	Price     float64 `json:"price"` // e.g., 0.65
	Shares    int64   `json:"shares"`
	Signature string  `json:"signature"` // Cryptographic EIP-712 security string
}

// OrderPayload represents the unindexed JSON metadata string packed inside Redis
type OrderPayload struct {
	UserID    string `json:"user_id"`
	Shares    int64  `json:"shares"`
	Signature string `json:"signature"`
}

func main() {
	// 1. Initialize Connection to AWS ElastiCache Redis Node
	// Read the connection link dynamically from your system environment configurations
	redisAddr := os.Getenv("REDIS_ENDPOINT")
	if redisAddr == "" {
		redisAddr = "localhost:6379" // Fallback local sandbox connection port
	}

	log.Printf("Connecting to ElastiCache Cluster at: %s", redisAddr)
	rdb = redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		Password:     "", // AWS ElastiCache has AUTH disabled by default inside secure VPCs
		DB:           0,  // Standard primary database index
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	// Perform an instant readiness check ping to verify the network connection loop
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Fatal: Network connection to Redis cluster failed: %v", err)
	}
	log.Println("Redis Cluster status verified: Ready.")

	// 2. Define HTTP Router Endpoints
	http.HandleFunc("/api/v1/bids", handleAddBid)
	http.HandleFunc("/health", handleHealthCheck)

	// 3. Start the High-Concurrency Engine Server
	serverPort := ":8080"
	log.Printf("Matching engine microservice successfully listening on port %s", serverPort)
	if err := http.ListenAndServe(serverPort, nil); err != nil {
		log.Fatalf("Fatal server breakdown: %v", err)
	}
}

// handleAddBid processes structural data parsing and database insertions
func handleAddBid(w http.ResponseWriter, r *http.Request) {
	// Restrict entry exclusively to POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed. Use POST.", http.StatusMethodNotAllowed)
		return
	}

	var req BidRequest
	// Extract and parse the raw JSON string input from the request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad Request: Invalid JSON structural alignment.", http.StatusBadRequest)
		return
	}

	// Simple validation rules check
	if req.MarketID == "" || req.UserID == "" || req.Price <= 0 || req.Price >= 1.0 || req.Shares <= 0 {
		http.Error(w, "Unprocessable Entity: Price bounds must sit strictly between $0.01 and $0.99.", http.StatusUnprocessableEntity)
		return
	}

	// 2. Format the payload string that will be saved inside the ZSET member field
	payloadBytes, err := json.Marshal(OrderPayload{
		UserID:    req.UserID,
		Shares:    req.Shares,
		Signature: req.Signature,
	})
	if err != nil {
		http.Error(w, "Internal Server Error: Data packaging failure.", http.StatusInternalServerError)
		return
	}

	// 3. Apply the Prediction Market Sort Rule: Flip the sign of the price!
	// This guarantees that the highest bid price ($0.65 -> -0.65) naturally sits at the absolute top of the index.
	redisScore := -req.Price
	redisKey := fmt.Sprintf("market:%s:bids", req.MarketID)

	// 4. Submit the transaction natively to the ElastiCache node via the Redis ZAdd protocol driver
	err = rdb.ZAdd(ctx, redisKey, redis.Z{
		Score:  redisScore,
		Member: string(payloadBytes),
	}).Err()

	if err != nil {
		log.Printf("Database write error processing market %s: %v", req.MarketID, err)
		http.Error(w, "Internal Server Error: Failed writing to cache node.", http.StatusInternalServerError)
		return
	}

	// 5. Send back a clean HTTP 201 Created confirmation response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status":"success","message":"Bid successfully queued inside the memory book."}`))
}

// handleHealthCheck provides the mandatory route for the AWS ALB target group health loops
func handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}
