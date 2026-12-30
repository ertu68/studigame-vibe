// Package db provides database operations including cleanup functions.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

// SweepExpired applies the retention rules. It runs every minute.
func SweepExpired(ctx context.Context, db *sql.DB) error {
	now := time.Now().UTC()
	for _, c := range cleanups {
		res, err := db.ExecContext(ctx, c.query, now.Add(-c.keep).Format(sqliteTime))
		if err != nil {
			return fmt.Errorf("sweep %s: %w", c.what, err)
		}
		if n, err := res.RowsAffected(); err == nil && n > 0 {
			slog.Info("Sweeper removed old rows", "what", c.what, "rows", n)
		}
	}
	return nil
}

// sqliteTime compares correctly as text with everything stored: timestamps
// written by the driver start with the same "date time" prefix.
const sqliteTime = "2006-01-02 15:04:05"

// cleanups are the retention rules. The Datenschutzerklärung names these
// periods, so change both together.
var cleanups = []struct {
	what  string
	keep  time.Duration
	query string
}{
	{"sessions", 0, `DELETE FROM sessions WHERE expires_at < ?`},
	{"password resets", 0, `DELETE FROM password_resets WHERE expires_at < ?`},
	{"verification tokens", 0, `DELETE FROM verification_tokens WHERE expires_at < ?`},
	{"unverified accounts", 7 * 24 * time.Hour, `DELETE FROM users WHERE verified = FALSE AND created_at < ?`},
	{"events", 30 * 24 * time.Hour, `DELETE FROM events WHERE created_at < ?`},
	{"messages", 90 * 24 * time.Hour, `DELETE FROM messages WHERE created_at < ?`},
	{"reports", 180 * 24 * time.Hour, `DELETE FROM reports WHERE created_at < ?`},
}
