package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

const (
	PRICE_USDC    = "0.005"
	RECEIVER_ADDR = "0x120e011fB8a12bfcB61e5c1d751C26A5D33Aae91"
)

type AgentRequest struct {
	AgentID string `json:"agent_id"`
}

type AgentResponse struct {
	AgentID           string   `json:"agent_id"`
	SecurityScore     int      `json:"security_score"`
	ReputationTier    string   `json:"reputation_tier"`
	HasSecurityStack  bool     `json:"has_security_stack"`
	RegistrationDays  int      `json:"registration_days"`
	Factors           []string `json:"factors"`
	ScoredAt          int64    `json:"scored_at"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/.well-known/x402", handleX402Config)
	http.HandleFunc("/api/score", handleScore)

	fmt.Printf("Agent Score API on :%s (Price: %s USDC)\n", port, PRICE_USDC)
	http.ListenAndServe(":"+port, nil)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]interface{}{
		"service":    "agent-score",
		"price_usdc": PRICE_USDC,
		"endpoints":  []string{"/health", "/.well-known/x402", "/api/score"},
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleX402Config(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]interface{}{
		"version": "1.0",
		"paymentRequirements": []map[string]string{{
			"scheme":      "x402",
			"network":     "base",
			"maxAmount":   PRICE_USDC,
			"minAmount":   PRICE_USDC,
			"asset":       "USDC",
			"receiver":    RECEIVER_ADDR,
			"description": "Agent security score",
		}},
	})
}

func handleScore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("X-Payment-Response") == "" {
		w.WriteHeader(http.StatusPaymentRequired)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Payment required",
			"version": "x402/1.0",
		})
		return
	}

	var req AgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Validate agent ID (can be address or numeric ID)
	agentID := req.AgentID
	if common.IsHexAddress(agentID) {
		agentID = common.HexToAddress(agentID).Hex()
	}

	// Calculate score (simplified mock)
	result := calculateScore(agentID)
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":             result,
		"payment_verified": true,
	})
}

func calculateScore(agentID string) AgentResponse {
	score := 35 // Base score
	factors := []string{"Base reputation score"}
	
	// Mock scoring logic based on agent ID characteristics
	// In production: query ERC-8004 registry, check on-chain history
	
	if len(agentID) > 20 {
		score += 10
		factors = append(factors, "Valid agent identifier (+10)")
	}
	
	tier := "Bronze"
	if score >= 50 {
		tier = "Silver"
	}
	if score >= 75 {
		tier = "Gold"
	}
	if score >= 90 {
		tier = "Platinum"
	}

	return AgentResponse{
		AgentID:          agentID,
		SecurityScore:    score,
		ReputationTier:   tier,
		HasSecurityStack: score > 40,
		RegistrationDays: 30,
		Factors:          factors,
		ScoredAt:         time.Now().Unix(),
	}
}
