package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"flashmarket/backend/internal/auctions"
	"flashmarket/backend/internal/auth"
	"flashmarket/backend/internal/config"
	"flashmarket/backend/internal/httpapi"
	"flashmarket/backend/internal/products"
)

func main() {
	// Authentication needs PostgreSQL at startup; fail early if it is unavailable.
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal(err)
	}
	address := ":" + config.Env("API_PORT", "8080")
	log.Printf("API listening on %s", address)
	// Local HTTP uses an insecure cookie; deployments set COOKIE_SECURE=true over HTTPS.
	log.Fatal(http.ListenAndServe(address, httpapi.HandlerWithAuctions(auth.New(pool), config.Env("FRONTEND_ORIGIN", "http://localhost:5173"), os.Getenv("COOKIE_SECURE") == "true", &auctions.Store{DB: pool}, &products.Store{DB: pool})))
}
