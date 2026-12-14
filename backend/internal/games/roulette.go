package games

import (
	"crypto/rand"
	"encoding/json"
	"math/big"
	"net/http"

	"gambledle/internal/auth"
)

const (
	RouletteMinChip  = 5
	RouletteMaxTotal = 1000
	RouletteMaxBets  = 40
)

var redNumbers = map[int]bool{
	1: true, 3: true, 5: true, 7: true, 9: true, 12: true, 14: true, 16: true, 18: true,
	19: true, 21: true, 23: true, 25: true, 27: true, 30: true, 32: true, 34: true, 36: true,
}

func colorOf(n int) string {
	switch {
	case n == 0:
		return "green"
	case redNumbers[n]:
		return "red"
	default:
		return "black"
	}
}

type rouletteBet struct {
	Type   string `json:"type"`   // straight, red, black, even, odd, low, high, dozen, column
	Value  int    `json:"value"`  // straight: 0-36, dozen/column: 1-3, otherwise ignored
	Amount int    `json:"amount"`
}

func (b rouletteBet) valid() bool {
	switch b.Type {
	case "straight":
		if b.Value < 0 || b.Value > 36 {
			return false
		}
	case "dozen", "column":
		if b.Value < 1 || b.Value > 3 {
			return false
		}
	case "red", "black", "even", "odd", "low", "high":
	default:
		return false
	}
	return b.Amount >= RouletteMinChip && b.Amount <= RouletteMaxTotal
}

func (b rouletteBet) wins(n int) bool {
	if b.Type == "straight" {
		return n == b.Value
	}
	if n == 0 { // zero loses every outside bet
		return false
	}
	switch b.Type {
	case "red":
		return redNumbers[n]
	case "black":
		return !redNumbers[n]
	case "even":
		return n%2 == 0
	case "odd":
		return n%2 == 1
	case "low":
		return n <= 18
	case "high":
		return n >= 19
	case "dozen":
		return (n-1)/12+1 == b.Value
	case "column":
		return (n-1)%3+1 == b.Value
	}
	return false
}

// Total multiplier applied to the stake (stake included)
func (b rouletteBet) multiplier() int {
	switch b.Type {
	case "straight":
		return 36
	case "dozen", "column":
		return 3
	default:
		return 2
	}
}

func (h *Handler) PlayRoulette(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "Not authenticated", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	var req struct {
		Bets []rouletteBet `json:"bets"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	if len(req.Bets) == 0 || len(req.Bets) > RouletteMaxBets {
		http.Error(w, "Invalid number of bets", http.StatusBadRequest)
		return
	}
	total := 0
	for _, b := range req.Bets {
		if !b.valid() {
			http.Error(w, "Invalid bet", http.StatusBadRequest)
			return
		}
		total += b.Amount
	}
	if total > RouletteMaxTotal {
		http.Error(w, "Total bet too high (max 1000)", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	var points int
	if err := tx.QueryRow(ctx, "SELECT points FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&points); err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	if points < total {
		http.Error(w, "Not enough points", http.StatusBadRequest)
		return
	}

	nBig, err := rand.Int(rand.Reader, big.NewInt(37))
	if err != nil {
		http.Error(w, "Draw error", http.StatusInternalServerError)
		return
	}
	number := int(nBig.Int64())

	payout := 0
	for _, b := range req.Bets {
		if b.wins(number) {
			payout += b.Amount * b.multiplier()
		}
	}
	newBalance := points - total + payout

	if _, err := tx.Exec(ctx, "UPDATE users SET points = $1 WHERE id = $2", newBalance, userID); err != nil {
		http.Error(w, "Balance update error", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "Commit error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"number":      number,
		"color":       colorOf(number),
		"payout":      payout,
		"new_balance": newBalance,
	})
}