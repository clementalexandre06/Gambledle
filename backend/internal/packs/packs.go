package packs

import (
	"crypto/rand"
	"encoding/json"
	"math/big"
	"net/http"

	"gambledle/internal/auth"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	DB *pgxpool.Pool
}

type Card struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Rarity   string `json:"rarity"`
	Category string `json:"category"`
	Weight   int    `json:"-"`
	ImageURL string `json:"image_url"`
}

type PackDef struct {
	Name       string
	Price      int
	Categories []string
}

var packOrder = []string{"constellations", "solar"}

var packDefs = map[string]PackDef{
	"constellations": {Name: "Pack Constellations", Price: 100, Categories: []string{"constellation"}},
	"solar":          {Name: "Pack Système solaire", Price: 300, Categories: []string{"star", "planet", "moon"}},
}

func (h *Handler) ListPacks(w http.ResponseWriter, r *http.Request) {
	type info struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Price int    `json:"price"`
	}
	out := []info{}
	for _, id := range packOrder {
		d := packDefs[id]
		out = append(out, info{id, d.Name, d.Price})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (h *Handler) OpenPack(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}
	ctx := r.Context()

	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	var req struct {
		Pack string `json:"pack"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Requête invalide", http.StatusBadRequest)
		return
	}
	def, valid := packDefs[req.Pack]
	if !valid {
		http.Error(w, "Pack inconnu", http.StatusBadRequest)
		return
	}

	tx, err := h.DB.Begin(ctx)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	var currentPoints int
	err = tx.QueryRow(ctx, "SELECT points FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&currentPoints)
	if err != nil {
		http.Error(w, "Utilisateur introuvable", http.StatusNotFound)
		return
	}
	if currentPoints < def.Price {
		http.Error(w, "Points insuffisants", http.StatusBadRequest)
		return
	}

	rows, err := tx.Query(ctx,
		"SELECT id, name, rarity, category, weight, image_url FROM cards WHERE category = ANY($1)",
		def.Categories)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	var catalog []Card
	totalWeight := 0
	for rows.Next() {
		var c Card
		if err := rows.Scan(&c.ID, &c.Name, &c.Rarity, &c.Category, &c.Weight, &c.ImageURL); err != nil {
			rows.Close()
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}
		catalog = append(catalog, c)
		totalWeight += c.Weight
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	if len(catalog) == 0 || totalWeight <= 0 {
		http.Error(w, "Catalogue vide", http.StatusInternalServerError)
		return
	}

	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(totalWeight)))
	if err != nil {
		http.Error(w, "Erreur de tirage", http.StatusInternalServerError)
		return
	}
	roll := int(nBig.Int64())

	var wonCard Card
	acc := 0
	for _, c := range catalog {
		acc += c.Weight
		if roll < acc {
			wonCard = c
			break
		}
	}

	newBalance := currentPoints - def.Price
	if _, err = tx.Exec(ctx, "UPDATE users SET points = $1 WHERE id = $2", newBalance, userID); err != nil {
		http.Error(w, "Erreur mise à jour solde", http.StatusInternalServerError)
		return
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO user_cards (user_id, card_id, quantity)
		VALUES ($1, $2, 1)
		ON CONFLICT (user_id, card_id)
		DO UPDATE SET quantity = user_cards.quantity + 1
	`, userID, wonCard.ID)
	if err != nil {
		http.Error(w, "Erreur ajout carte", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "Erreur validation", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"card": wonCard, "new_balance": newBalance})
}

type CollectionCard struct {
	Card
	Quantity int `json:"quantity"`
}

func (h *Handler) ListCards(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}
	rows, err := h.DB.Query(r.Context(), `
		SELECT c.id, c.name, c.rarity, c.category, c.image_url, COALESCE(uc.quantity, 0)
		FROM cards c
		LEFT JOIN user_cards uc ON uc.card_id = c.id AND uc.user_id = $1
		ORDER BY c.id`, userID)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	cards := []CollectionCard{}
	for rows.Next() {
		var c CollectionCard
		if err := rows.Scan(&c.ID, &c.Name, &c.Rarity, &c.Category, &c.ImageURL, &c.Quantity); err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}
		cards = append(cards, c)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cards)
}