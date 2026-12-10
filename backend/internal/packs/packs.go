package packs

import (
	"encoding/json"
	"net/http"
	"crypto/rand"
	"math/big"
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
	Weight   int    `json:"-"` // Caché du JSON envoyé au client
	ImageURL string `json:"image_url"`
}

const PackPrice = 100

func (h *Handler) OpenPack(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}
	ctx := r.Context()

	// 1. Démarrage d'une transaction SQL atomique
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	// 2. Verrouillage de la ligne joueur (FOR UPDATE bloque les requêtes simultanées)
	var currentPoints int
	err = tx.QueryRow(ctx, "SELECT points FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&currentPoints)
	if err != nil {
		http.Error(w, "Utilisateur introuvable", http.StatusNotFound)
		return
	}

	if currentPoints < PackPrice {
		http.Error(w, "Points insuffisants (100 requis)", http.StatusBadRequest)
		return
	}

	// 3. Récupération des cartes et calcul de la somme des poids
	rows, err := tx.Query(ctx, "SELECT id, name, rarity, weight, image_url FROM cards")
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	var catalog []Card
	totalWeight := 0
	for rows.Next() {
		var c Card
		if err := rows.Scan(&c.ID, &c.Name, &c.Rarity, &c.Weight, &c.ImageURL); err != nil {
			rows.Close()
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}
		catalog = append(catalog, c)
		totalWeight += c.Weight
	}
	rows.Close() // libère la connexion avant les Exec suivants de la transaction
	if err := rows.Err(); err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	if len(catalog) == 0 || totalWeight <= 0 {
		http.Error(w, "Catalogue vide", http.StatusInternalServerError)
		return
	}

	// 4. Tirage aléatoire cryptographiquement sûr (CSPRNG)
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

	// 5. Débit des points et ajout de la carte dans l'inventaire (UPSERT)
	newBalance := currentPoints - PackPrice
	_, err = tx.Exec(ctx, "UPDATE users SET points = $1 WHERE id = $2", newBalance, userID)
	if err != nil {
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

	// 6. Validation définitive de la transaction
	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "Erreur validation", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"card":        wonCard,
		"new_balance": newBalance,
	})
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
		SELECT c.id, c.name, c.rarity, c.image_url, COALESCE(uc.quantity, 0)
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
		if err := rows.Scan(&c.ID, &c.Name, &c.Rarity, &c.ImageURL, &c.Quantity); err != nil {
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