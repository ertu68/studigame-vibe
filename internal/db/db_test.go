package db

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The copy must contain what is still only in the WAL.
func TestBackupOfLiveDatabase(t *testing.T) {
	dir := t.TempDir()
	conn, err := Open(filepath.Join(dir, "live.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.Exec(`INSERT INTO users (name, email, password_hash) VALUES ('A', 'a@example.com', 'x')`); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "copy.db")
	if err := Backup(conn, target); err != nil {
		t.Fatal(err)
	}
	restored, err := Open(target)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = restored.Close() }()
	var n int
	if err := restored.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("users in backup: %d, %v", n, err)
	}
}

func TestSweepExpiredKeepsWhatIsStillNeeded(t *testing.T) {
	conn, err := Open(filepath.Join(t.TempDir(), "sweep.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.Exec(`INSERT INTO users (name, email, password_hash, verified, created_at) VALUES
		('old', 'old@example.com', 'x', FALSE, datetime('now', '-8 days')),
		('new', 'new@example.com', 'x', FALSE, datetime('now', '-1 day')),
		('verified', 'v@example.com', 'x', TRUE, datetime('now', '-300 days'))`); err != nil {
		t.Fatal(err)
	}
	if err := SweepExpired(context.Background(), conn); err != nil {
		t.Fatal(err)
	}
	var names string
	if err := conn.QueryRow(`SELECT group_concat(name, ',') FROM (SELECT name FROM users ORDER BY id)`).Scan(&names); err != nil {
		t.Fatal(err)
	}
	if names != "new,verified" {
		t.Fatalf("remaining users: %s", names)
	}
}

// Names that differ only in case were allowed before 0014 and must not stop the
// upgrade.
func TestMigrationRenamesDuplicateNames(t *testing.T) {
	conn, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	conn.SetMaxOpenConns(1)
	files, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if strings.Contains(file, "0014") {
			for _, q := range []string{
				`INSERT INTO users (id, name, email, password_hash) VALUES (1, 'A', 'a@example.com', 'x'), (2, 'B', 'b@example.com', 'x')`,
				`INSERT INTO characters (id, user_id, edition_id, name, subject_id) VALUES (1, 1, 1, 'Tessa', 1), (2, 2, 1, 'tessa', 1)`,
			} {
				if _, err := conn.Exec(q); err != nil {
					t.Fatal(err)
				}
			}
		}
		content, err := migrationsFS.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Exec(string(content)); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	var names string
	if err := conn.QueryRow(`SELECT group_concat(name, ',') FROM (SELECT name FROM characters ORDER BY id)`).Scan(&names); err != nil {
		t.Fatal(err)
	}
	if names != "Tessa,tessa 2" {
		t.Fatalf("names: %s", names)
	}
}

// Admin commands run in a second process next to the live server.
func TestSecondConnectionWaitsForLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "live.db")
	var conns [2]*sql.DB
	for i := range conns {
		conn, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = conn.Close() }()
		conns[i] = conn
	}
	tx, err := conns[0].Begin()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := conns[1].Exec(`UPDATE users SET banned = TRUE`)
		done <- err
	}()
	time.Sleep(100 * time.Millisecond)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatalf("did not wait: %v", err)
	}
}
