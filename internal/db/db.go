// Package db opens the SQLite database and applies migrations.
package db

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Open opens the SQLite database and applies pending migrations.
func Open(path string) (*sql.DB, error) {
	// The admin commands open the live database from a second process, so both
	// sides wait for the lock, and transactions take it up front: a read lock
	// cannot be upgraded once the other side has written.
	dsn := fmt.Sprintf("file:%s?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)", path)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	// SQLite allows one writer at a time; a single connection avoids SQLITE_BUSY
	// under concurrent goroutines without needing a connection-pool tuneup yet.
	conn.SetMaxOpenConns(1)

	if err := applyMigrations(conn); err != nil {
		if closeErr := conn.Close(); closeErr != nil {
			return nil, errors.Join(fmt.Errorf("apply migrations: %w", err), fmt.Errorf("close database: %w", closeErr))
		}
		return nil, fmt.Errorf("apply migrations: %w", err)
	}
	return conn, nil
}

// Backup writes a consistent copy of the live database, WAL included. The
// target must not exist yet.
func Backup(conn *sql.DB, target string) error {
	_, err := conn.Exec(`VACUUM INTO ?`, target)
	return err
}

// applyMigrations applies all pending migrations in order.
func applyMigrations(db *sql.DB) (retErr error) {
	// Ensure migrations table exists - CREATE TABLE IF NOT EXISTS to handle existing table
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		return fmt.Errorf("create migrations table: %w", err)
	}

	// Get list of applied migrations
	applied := make(map[string]bool)
	rows, err := db.Query(`SELECT version FROM schema_migrations ORDER BY version`)
	if err != nil {
		return fmt.Errorf("query applied migrations: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close applied migrations: %w", err))
		}
	}()
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return fmt.Errorf("scan migration version: %w", err)
		}
		applied[version] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate migrations: %w", err)
	}

	// Get all migration files
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	// Sort by filename to ensure correct order
	filenames := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			filenames = append(filenames, entry.Name())
		}
	}
	sort.Strings(filenames)

	// Apply pending migrations
	for _, filename := range filenames {
		version := strings.TrimSuffix(filename, ".sql")
		if applied[version] {
			continue
		}

		// Read migration content
		content, err := fs.ReadFile(migrationsFS, "migrations/"+filename)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", filename, err)
		}

		// Apply migration in a transaction
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin transaction for %s: %w", filename, err)
		}

		// Execute migration SQL
		if _, err := tx.Exec(string(content)); err != nil {
			return errors.Join(
				fmt.Errorf("apply migration %s: %w", filename, err),
				rollbackMigration(tx, filename),
			)
		}

		// Record successful application
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, version); err != nil {
			return errors.Join(
				fmt.Errorf("record migration %s: %w", filename, err),
				rollbackMigration(tx, filename),
			)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", filename, err)
		}

		slog.Info("Applied migration", "file", filename)
	}

	return nil
}

func rollbackMigration(tx *sql.Tx, filename string) error {
	if err := tx.Rollback(); err != nil {
		return fmt.Errorf("rollback migration %s: %w", filename, err)
	}
	return nil
}
