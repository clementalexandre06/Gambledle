package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"context"
	"log"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	DB *pgxpool.Pool
}

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	// Limite la taille du JSON entrant à 4 Ko (protection anti-DoS)
	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Requête invalide", http.StatusBadRequest)
		return
	}

	username := strings.TrimSpace(req.Username)
	if len(username) < 3 || len(username) > 32 || len(req.Password) < 8 {
		http.Error(w, "Pseudo (3-32 car.) ou mot de passe (min 8 car.) invalide", http.StatusBadRequest)
		return
	}

	// Hachage Argon2id avec sel aléatoire intégré
	hash, err := argon2id.CreateHash(req.Password, argon2id.DefaultParams)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	_, err = h.DB.Exec(r.Context(),
		"INSERT INTO users (username, password_hash) VALUES ($1, $2)",
		username, hash,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "Ce pseudo est déjà pris", http.StatusConflict)
			return
		}
		log.Printf("Erreur SQL Register : %v", err) // <-- Affiche la vraie cause dans ton terminal
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Compte créé avec 500 points"})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Requête invalide", http.StatusBadRequest)
		return
	}

	var userID int
	var passwordHash string
	err := h.DB.QueryRow(r.Context(),
		"SELECT id, password_hash FROM users WHERE username = $1",
		strings.TrimSpace(req.Username),
	).Scan(&userID, &passwordHash)

	// Message volontairement identique que l'utilisateur existe ou non (anti-énumération)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Identifiants incorrects", http.StatusUnauthorized)
		return
	} else if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	match, err := argon2id.ComparePasswordAndHash(req.Password, passwordHash)
	if err != nil || !match {
		http.Error(w, "Identifiants incorrects", http.StatusUnauthorized)
		return
	}

	// Génération d'un token de session cryptographiquement aléatoire (32 octets)
	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	tokenString := hex.EncodeToString(rawToken)

	// On ne stocke que le hash SHA-256 du token en base
	sum := sha256.Sum256([]byte(tokenString))
	tokenHash := hex.EncodeToString(sum[:])
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	_, err = h.DB.Exec(r.Context(),
		"INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)",
		tokenHash, userID, expiresAt,
	)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}

	// Envoi du cookie sécurisé au navigateur
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    tokenString,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,                 // Inaccessible en JavaScript (anti-XSS)
		SameSite: http.SameSiteStrictMode, // Bloque les requêtes cross-site (anti-CSRF)
		Secure:   false,                // Passer à true en production (HTTPS)
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Connecté"})
}

type contextKey string

const UserIDKey contextKey = "userID"

// RequireAuth protège les routes privées en vérifiant le cookie de session
func (h *Handler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil || cookie.Value == "" {
			http.Error(w, "Non authentifié", http.StatusUnauthorized)
			return
		}

		sum := sha256.Sum256([]byte(cookie.Value))
		tokenHash := hex.EncodeToString(sum[:])

		var userID int
		err = h.DB.QueryRow(r.Context(),
			"SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > NOW()",
			tokenHash,
		).Scan(&userID)

		if err != nil {
			http.Error(w, "Session invalide ou expirée", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

const DailyBonus = 100

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}
	var username string
	var points int
	var canClaim bool
	err := h.DB.QueryRow(r.Context(), `
		SELECT username, points, (last_daily_claim IS NULL OR last_daily_claim < CURRENT_DATE)
		FROM users WHERE id = $1`, userID).Scan(&username, &points, &canClaim)
	if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"username": username, "points": points, "can_claim_daily": canClaim,
	})
}

func (h *Handler) ClaimDaily(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserID(r.Context())
	if !ok {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}
	var points int
	err := h.DB.QueryRow(r.Context(), `
		UPDATE users SET points = points + $2, last_daily_claim = CURRENT_DATE
		WHERE id = $1 AND (last_daily_claim IS NULL OR last_daily_claim < CURRENT_DATE)
		RETURNING points`, userID, DailyBonus).Scan(&points)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Bonus déjà récupéré aujourd'hui", http.StatusConflict)
		return
	} else if err != nil {
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"points": points})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session_token"); err == nil {
		sum := sha256.Sum256([]byte(c.Value))
		h.DB.Exec(r.Context(), "DELETE FROM sessions WHERE token_hash = $1", hex.EncodeToString(sum[:]))
	}
	http.SetCookie(w, &http.Cookie{Name: "session_token", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	w.WriteHeader(http.StatusNoContent)
}

func UserID(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(UserIDKey).(int)
	return id, ok
}
