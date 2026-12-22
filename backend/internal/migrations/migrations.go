package migrations

import (
    "context"
    "embed"
    "fmt"
    "sort"
    "strings"

    "github.com/jackc/pgx/v5/pgxpool"
)

//go:embed sql
var files embed.FS

// Run applies each embedded SQL migration once, in filename order and in its own transaction.
func Run(ctx context.Context, databaseURL string) error {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil { return err }
    defer pool.Close()
    if err := pool.Ping(ctx); err != nil { return err }
    if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil { return err }
    entries, err := files.ReadDir("sql")
    if err != nil { return err }
    names := make([]string, 0, len(entries))
    for _, entry := range entries { if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") { names = append(names, entry.Name()) } }
    sort.Strings(names)
    for _, name := range names {
        tx, err := pool.Begin(ctx)
        if err != nil { return err }
        var applied bool
        err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name=$1)`, name).Scan(&applied)
        if err == nil && !applied {
            var sql []byte
            sql, err = files.ReadFile("sql/" + name)
            if err == nil { _, err = tx.Exec(ctx, string(sql)) }
            if err == nil { _, err = tx.Exec(ctx, `INSERT INTO schema_migrations(name) VALUES($1)`, name) }
        }
        if err != nil { _ = tx.Rollback(ctx); return fmt.Errorf("migration %s: %w", name, err) }
        if err = tx.Commit(ctx); err != nil { return err }
    }
    return nil
}
