// Starts the Go HTTP API and auction activation worker using a shared PostgreSQL pool. Handles graceful shutdown.

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	// Bound pool acquisition and the PostgreSQL round trip before serving HTTP.
	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 5*time.Second)
	err = pool.Ping(startupCtx)
	cancelStartup()
	if err != nil {
		log.Fatalf("PostgreSQL startup check failed: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	auctionStore := &auctions.Store{DB: pool}
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		auctionStore.RunActivation(ctx)
	}()

	// Shut down HTTP and cancel the worker before closing their shared pool.
	server := &http.Server{
		// Bound slow clients while leaving room for normal JSON API requests.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		Addr:              ":" + config.Env("API_PORT", "8080"),
		Handler:           httpapi.WithReadiness(httpapi.HandlerWithAuctions(auth.New(pool), config.Env("FRONTEND_ORIGIN", "http://localhost:5173"), os.Getenv("COOKIE_SECURE") == "true", auctionStore, &products.Store{DB: pool}), pool.Ping),
	}
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("API shutdown: %v", err)
			_ = server.Close()
		}
	}()
	log.Printf("API listening on %s", server.Addr)
	err = server.ListenAndServe()
	stop()
	<-workerDone
	<-shutdownDone
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
