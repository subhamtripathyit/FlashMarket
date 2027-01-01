// Runs the PostgreSQL schema migrations from the command line.

package main

import (
    "context"
    "log"
    "os"
    "flashmarket/backend/internal/migrations"
)

func main() {
    url := os.Getenv("DATABASE_URL")
    if url == "" { log.Fatal("DATABASE_URL is required") }
    if err := migrations.Run(context.Background(), url); err != nil { log.Fatal(err) }
    log.Println("migrations complete")
}
