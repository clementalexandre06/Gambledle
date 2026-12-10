package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"gambledle/internal/packs"
	"gambledle/internal/auth"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := "postgres://devuser:devpassword@localhost:5432/monjeu?sslmode=disable"
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Impossible de se connecter à Postgres : %v", err)
	}
	defer pool.Close()

	authHandler := &auth.Handler{DB: pool}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	
	mux.HandleFunc("POST /api/register", authHandler.Register)
	mux.HandleFunc("POST /api/login", authHandler.Login)

	//packs
	packHandler := &packs.Handler{DB: pool}
	mux.HandleFunc("POST /api/packs/open", authHandler.RequireAuth(packHandler.OpenPack))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Serveur Go lancé sur http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, corsMiddleware(mux)))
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