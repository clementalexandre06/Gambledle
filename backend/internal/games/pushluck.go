package games

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"net/http"

	"gambledle/internal/auth"

	"github.com/jackc/pgx/v5"
)

const (
	PylMinBet        = 10
	PylMaxBet        = 500
	PylMaxSteps      = 10
	pylSurviveChance = 800 // sur 1000 -> 80 %
)

// Multiplier x100 after `step` successful jumps. 0 at step 0 (nothing to cash out).
func pylMult(step int) int {
	if step < 1 {
		return 0
	}
	return int(math.Floor(97 / math.Pow(0.8, float64(step))))
}

func pylTable() []float64 {
	t := make([]float64, PylMaxSteps)
	for i := range t {
		t[i] = float64(pylMult(i+1)) / 100
	}
	return t
}

type pylState struct {
	Active      bool      `json:"active"`
	Bet         int       `json:"bet"`
	Step        int       `json:"step"`
	Multiplier  float64   `json:"multiplier"`
	Payout      int       `json:"payout"`
	Status      string    `json:"status,omitempty"` // safe, crashed, cashed_out
	NewBalance  *int      `json:"new_balance,omitempty"`
	MinBet      int       `json:"min_bet"`
	MaxBet      int       `json:"max_bet"`
	Multipliers []float64 `json:"multipliers"`
}

func newPylState(active bool, bet, step int) pylState {
	return pylState{
		Active:      active,
		Bet:         bet,
		Step:        step,
		Multiplier:  float64(pylMult(step)) / 100,
		Payout:      bet * pylMult(step) / 100,
		MinBet:      PylMinBet,
		MaxBet:      PylMaxBet,
		Multipliers: pylTable(),
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// Starts a transaction and locks the user's row (serializes concurrent requests).
func (h *Handler) lockUser(ctx context.Context, userID int) (pgx.Tx, int, error) {
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	var points int
	if err := tx.QueryRow(ctx, "SELECT points FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&points); err != nil {
		tx.Rollback(ctx)
		return nil, 0, err
	}
	return tx, points, nil
}

func (h *Handler) PylState(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "Not authenticated", http.StatusUnauthorized)
		return
	}
	var bet, step int
	err := h.DB.QueryRow(r.Context(), "SELECT bet, step FROM pyl_games WHERE user_id = $1", userID).Scan(&bet, &step)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, newPylState(false, 0, 0))
		return
	} else if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, newPylState(true, bet, step))
}

func (h *Handler) PylStart(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "Not authenticated", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	var req struct {
		Bet int `json:"bet"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Bet < PylMinBet || req.Bet > PylMaxBet {
		http.Error(w, "Invalid bet", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	tx, points, err := h.lockUser(ctx, userID)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	if points < req.Bet {
		http.Error(w, "Not enough points", http.StatusBadRequest)
		return
	}
	var exists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pyl_games WHERE user_id = $1)", userID).Scan(&exists); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	if exists {
		http.Error(w, "A game is already in progress", http.StatusConflict)
		return
	}

	newBalance := points - req.Bet
	if _, err := tx.Exec(ctx, "UPDATE users SET points = $1 WHERE id = $2", newBalance, userID); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	if _, err := tx.Exec(ctx, "INSERT INTO pyl_games (user_id, bet, step) VALUES ($1, $2, 0)", userID, req.Bet); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	resp := newPylState(true, req.Bet, 0)
	resp.NewBalance = &newBalance
	writeJSON(w, resp)
}

func (h *Handler) PylAdvance(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "Not authenticated", http.StatusUnauthorized)
		return
	}
	ctx := r.Context()
	tx, points, err := h.lockUser(ctx, userID)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	var bet, step int
	err = tx.QueryRow(ctx, "SELECT bet, step FROM pyl_games WHERE user_id = $1", userID).Scan(&bet, &step)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "No game in progress", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	n, err := rand.Int(rand.Reader, big.NewInt(1000))
	if err != nil {
		http.Error(w, "Draw error", http.StatusInternalServerError)
		return
	}

	// Crash: the bet was already debited at start, so just end the game.
	if n.Int64() >= pylSurviveChance {
		if _, err := tx.Exec(ctx, "DELETE FROM pyl_games WHERE user_id = $1", userID); err != nil {
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}
		resp := newPylState(false, bet, step)
		resp.Status = "crashed"
		resp.Multiplier, resp.Payout = 0, 0
		resp.NewBalance = &points
		writeJSON(w, resp)
		return
	}

	step++
	resp := newPylState(true, bet, step)
	resp.Status = "safe"

	if step >= PylMaxSteps { // automatic cash out
		newBalance := points + resp.Payout
		if _, err := tx.Exec(ctx, "UPDATE users SET points = $1 WHERE id = $2", newBalance, userID); err != nil {
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx, "DELETE FROM pyl_games WHERE user_id = $1", userID); err != nil {
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}
		resp.Active = false
		resp.Status = "cashed_out"
		resp.NewBalance = &newBalance
	} else if _, err := tx.Exec(ctx, "UPDATE pyl_games SET step = $1 WHERE user_id = $2", step, userID); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, resp)
}

func (h *Handler) PylCashout(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "Not authenticated", http.StatusUnauthorized)
		return
	}
	ctx := r.Context()
	tx, points, err := h.lockUser(ctx, userID)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	var bet, step int
	err = tx.QueryRow(ctx, "SELECT bet, step FROM pyl_games WHERE user_id = $1", userID).Scan(&bet, &step)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "No game in progress", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	if step < 1 {
		http.Error(w, "Jump at least once before cashing out", http.StatusBadRequest)
		return
	}

	resp := newPylState(false, bet, step)
	newBalance := points + resp.Payout
	if _, err := tx.Exec(ctx, "UPDATE users SET points = $1 WHERE id = $2", newBalance, userID); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	if _, err := tx.Exec(ctx, "DELETE FROM pyl_games WHERE user_id = $1", userID); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	resp.Status = "cashed_out"
	resp.NewBalance = &newBalance
	writeJSON(w, resp)
}