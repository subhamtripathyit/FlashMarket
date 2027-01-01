// Applies embedded SQL migrations in filename order and records each successful migration in PostgreSQL.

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
    // Keep a record of migration filenames so each file is applied only once.
    if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil { return err }
    entries, err := files.ReadDir("sql")
    if err != nil { return err }
    names := make([]string, 0, len(entries))
    for _, entry := range entries { if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") { names = append(names, entry.Name()) } }
    // Numbered filenames determine the order in which schema changes run.
    sort.Strings(names)
    for _, name := range names {
        tx, err := pool.Begin(ctx)
        if err != nil { return err }
        // Read the migration history before running this SQL file.
        var applied bool
        err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name=$1)`, name).Scan(&applied)
        if err == nil && !applied {
            var sql []byte
            sql, err = files.ReadFile("sql/" + name)
            if err == nil { _, err = tx.Exec(ctx, string(sql)) }
            // Record success in the same transaction as the schema change. Both roll back if either fails.
            if err == nil { _, err = tx.Exec(ctx, `INSERT INTO schema_migrations(name) VALUES($1)`, name) }
        }
        if err != nil { _ = tx.Rollback(ctx); return fmt.Errorf("migration %s: %w", name, err) }
        if err = tx.Commit(ctx); err != nil { return err }
    }
    return nil
}
