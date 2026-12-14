package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"gambledle/internal/packs"
	"gambledle/internal/auth"
	"gambledle/internal/games"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL manquante")
	}
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Impossible de se connecter à Postgres : %v", err)
	}
	defer pool.Close()

	authHandler := &auth.Handler{DB: pool}
	packHandler := &packs.Handler{DB: pool}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /api/register", authHandler.Register)
	mux.HandleFunc("POST /api/login", authHandler.Login)
	mux.HandleFunc("POST /api/logout", authHandler.RequireAuth(authHandler.Logout))
	mux.HandleFunc("GET /api/me", authHandler.RequireAuth(authHandler.Me))

	mux.HandleFunc("POST /api/packs/open", authHandler.RequireAuth(packHandler.OpenPack))
	mux.HandleFunc("GET /api/cards", authHandler.RequireAuth(packHandler.ListCards))
	
	mux.HandleFunc("POST /api/daily", authHandler.RequireAuth(authHandler.ClaimDaily))
	mux.HandleFunc("GET /api/packs", authHandler.RequireAuth(packHandler.ListPacks))

	gamesHandler := &games.Handler{DB: pool}
	mux.HandleFunc("GET /api/games/plinko/config", authHandler.RequireAuth(gamesHandler.PlinkoConfig))
	mux.HandleFunc("POST /api/games/plinko", authHandler.RequireAuth(gamesHandler.PlayPlinko))

	mux.HandleFunc("POST /api/games/roulette", authHandler.RequireAuth(gamesHandler.PlayRoulette))

	mux.HandleFunc("GET /api/games/pyl", authHandler.RequireAuth(gamesHandler.PylState))
	mux.HandleFunc("POST /api/games/pyl/start", authHandler.RequireAuth(gamesHandler.PylStart))
	mux.HandleFunc("POST /api/games/pyl/advance", authHandler.RequireAuth(gamesHandler.PylAdvance))
	mux.HandleFunc("POST /api/games/pyl/cashout", authHandler.RequireAuth(gamesHandler.PylCashout))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           corsMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Serveur Go lancé sur http://localhost:%s", port)
	log.Fatal(srv.ListenAndServe())
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}