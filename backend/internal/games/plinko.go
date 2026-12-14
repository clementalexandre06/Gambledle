package games

import (
	"crypto/rand"
	"encoding/json"
	"net/http"

	"gambledle/internal/auth"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	DB *pgxpool.Pool
}

const (
	Rows   = 8
	MinBet = 10
	MaxBet = 500
)

// Multiplicateurs x10 (entiers, pas de float sur de l'argent). 9 cases pour 8 rangées.
var multipliers = map[string][]int{
	"low":    {56, 21, 11, 10, 5, 10, 11, 21, 56},
	"medium": {130, 30, 13, 7, 4, 7, 13, 30, 130},
	"high":   {290, 40, 15, 3, 2, 3, 15, 40, 290},
}

func (h *Handler) PlinkoConfig(w http.ResponseWriter, r *http.Request) {
	display := map[string][]float64{}
	for risk, ms := range multipliers {
		for _, m := range ms {
			display[risk] = append(display[risk], float64(m)/10)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"rows": Rows, "min_bet": MinBet, "max_bet": MaxBet, "multipliers": display,
	})
}

type plinkoRequest struct {
	Bet  int    `json:"bet"`
	Risk string `json:"risk"`
}

func (h *Handler) PlayPlinko(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	var req plinkoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Requête invalide", http.StatusBadRequest)
		return
	}
	table, valid := multipliers[req.Risk]
	if !valid || req.Bet < MinBet || req.Bet > MaxBet {
		http.Error(w, "Mise ou risque invalide", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	var points int
	if err := tx.QueryRow(ctx, "SELECT points FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&points); err != nil {
		http.Error(w, "Utilisateur introuvable", http.StatusNotFound)
		return
	}
	if points < req.Bet {
		http.Error(w, "Points insuffisants", http.StatusBadRequest)
		return
	}

	// Chemin : 1 bit aléatoire par rangée (0 = gauche, 1 = droite)
	var b [1]byte
	if _, err := rand.Read(b[:]); err != nil {
		http.Error(w, "Erreur de tirage", http.StatusInternalServerError)
		return
	}
	path := make([]int, Rows)
	slot := 0
	for i := 0; i < Rows; i++ {
		path[i] = int(b[0]>>i) & 1
		slot += path[i]
	}

	payout := req.Bet * table[slot] / 10
	newBalance := points - req.Bet + payout

	if _, err := tx.Exec(ctx, "UPDATE users SET points = $1 WHERE id = $2", newBalance, userID); err != nil {
		http.Error(w, "Erreur mise à jour solde", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "Erreur validation", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"path":        path,
		"slot":        slot,
		"multiplier":  float64(table[slot]) / 10,
		"payout":      payout,
		"new_balance": newBalance,
	})
}