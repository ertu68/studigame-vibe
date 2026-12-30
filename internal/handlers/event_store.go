package handlers

import (
	"database/sql"
	"time"
)

// Event is one line of "Was los war".
type Event struct {
	Title  string
	Detail string
	At     string
}

type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

// dbTime is the format of every created_at written by the game, identical to
// SQLite's CURRENT_TIMESTAMP so both compare as text.
func dbTime(t time.Time) string { return t.UTC().Format("2006-01-02 15:04:05") }

// addEvent records something that happened to a character. It is shown once as a
// notice and then stays in the log.
func addEvent(q execer, characterID int64, title, detail string, now time.Time) error {
	_, err := q.Exec(
		`INSERT INTO events (character_id, title, detail, created_at) VALUES (?, ?, ?, ?)`,
		characterID, title, detail, dbTime(now))
	return err
}

// takeUnseen returns the notices not shown yet and marks them as seen. Rows
// without a title are pure feedback to a click and are not kept.
func takeUnseen(db *sql.DB, characterID int64) (out []Event, retErr error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer rollback(tx, &retErr)
	out, err = queryEvents(tx, `SELECT title, detail, created_at FROM events WHERE character_id = ? AND seen = FALSE ORDER BY id`, characterID)
	if err != nil || len(out) == 0 {
		return nil, err
	}
	if _, err := tx.Exec(`DELETE FROM events WHERE character_id = ? AND title = ''`, characterID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`UPDATE events SET seen = TRUE WHERE character_id = ? AND seen = FALSE`, characterID); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// RecentEvents is the log for the dashboard, newest first.
func RecentEvents(db *sql.DB, characterID int64, limit int) ([]Event, error) {
	return queryEvents(db, `SELECT title, detail, created_at FROM events WHERE character_id = ? AND title <> '' ORDER BY id DESC LIMIT ?`, characterID, limit)
}

func queryEvents(q interface {
	Query(query string, args ...any) (*sql.Rows, error)
}, query string, args ...any) (out []Event, retErr error) {
	rows, err := q.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &retErr)
	for rows.Next() {
		var e Event
		var at time.Time
		if err := rows.Scan(&e.Title, &e.Detail, &at); err != nil {
			return nil, err
		}
		e.At = formatStamp(at)
		out = append(out, e)
	}
	return out, rows.Err()
}
