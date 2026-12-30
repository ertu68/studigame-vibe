package handlers

import (
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// maxMessageRunes keeps messages at note size.
const maxMessageRunes = 500

var (
	ErrMessageInvalid = errors.New("message empty or too long")
	ErrBlocked        = errors.New("recipient does not accept messages from sender")
)

// Message is a private message or a WG board entry, as shown to the reader.
type Message struct {
	ID       int64
	SenderID int64
	Sender   string
	Body     string
	At       string
	Mine     bool
}

// Conversation is one line of the inbox.
type Conversation struct {
	PartnerID int64
	Partner   string
	Body      string
	At        string
	Unread    int
}

func cleanMessage(body string) (string, error) {
	body = strings.TrimSpace(body)
	if body == "" || utf8.RuneCountInString(body) > maxMessageRunes {
		return "", ErrMessageInvalid
	}
	return body, nil
}

// SendMessage delivers a private message within an edition.
func SendMessage(db *sql.DB, from, to Character, body string, now time.Time) error {
	body, err := cleanMessage(body)
	if err != nil {
		return err
	}
	if from.ID == to.ID || from.EditionID != to.EditionID {
		return ErrCharacterNotFound
	}
	blocked, err := isBlocked(db, to.ID, from.ID)
	if err != nil {
		return err
	}
	if blocked {
		return ErrBlocked
	}
	_, err = db.Exec(`INSERT INTO messages (sender_id, recipient_id, body, created_at) VALUES (?, ?, ?, ?)`,
		from.ID, to.ID, body, dbTime(now))
	return err
}

// PostToWG writes on the board of the sender's WG.
func PostToWG(db *sql.DB, from Character, body string, now time.Time) error {
	body, err := cleanMessage(body)
	if err != nil {
		return err
	}
	if from.WGID == 0 {
		return ErrWGNotFound
	}
	return insertWGMessage(db, from, body, now)
}

// insertWGMessage also checks that the sender still lives there: from was loaded
// before the click was handled.
func insertWGMessage(q execer, from Character, body string, now time.Time) error {
	res, err := q.Exec(
		`INSERT INTO messages (sender_id, wg_id, body, created_at)
		 SELECT id, wg_id, ?, ? FROM characters WHERE id = ? AND wg_id = ?`,
		body, dbTime(now), from.ID, from.WGID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrWGNotFound)
	}
	return nil
}

// Inbox lists the conversations of a character, latest first. Banned partners
// are left out: their pages do not open anymore.
func Inbox(db *sql.DB, characterID int64) (out []Conversation, retErr error) {
	rows, err := db.Query(`
		WITH mine AS (
			SELECT id, CASE WHEN sender_id = ?1 THEN recipient_id ELSE sender_id END AS partner,
			       (recipient_id = ?1 AND read = FALSE) AS unread
			FROM messages WHERE wg_id IS NULL AND (sender_id = ?1 OR recipient_id = ?1)
		), latest AS (
			SELECT partner, MAX(id) AS id, SUM(unread) AS unread FROM mine GROUP BY partner
		)
		SELECT l.partner, c.name, m.body, m.created_at, l.unread
		FROM latest l JOIN messages m ON m.id = l.id JOIN characters c ON c.id = l.partner
		JOIN users u ON u.id = c.user_id AND u.banned = FALSE
		ORDER BY l.id DESC LIMIT 50`, characterID)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &retErr)
	for rows.Next() {
		var c Conversation
		var at time.Time
		if err := rows.Scan(&c.PartnerID, &c.Partner, &c.Body, &at, &c.Unread); err != nil {
			return nil, err
		}
		c.At = formatStamp(at)
		out = append(out, c)
	}
	return out, rows.Err()
}

// Thread returns the messages between two characters, newest first, and marks
// the received ones as read.
func Thread(db *sql.DB, me, partnerID int64) ([]Message, error) {
	if _, err := db.Exec(`UPDATE messages SET read = TRUE WHERE recipient_id = ? AND sender_id = ? AND read = FALSE`, me, partnerID); err != nil {
		return nil, err
	}
	return queryMessages(db, me, `
		SELECT m.id, m.sender_id, c.name, m.body, m.created_at FROM messages m JOIN characters c ON c.id = m.sender_id
		WHERE m.wg_id IS NULL AND ((m.sender_id = ?1 AND m.recipient_id = ?2) OR (m.sender_id = ?2 AND m.recipient_id = ?1))
		ORDER BY m.id DESC LIMIT 50`, me, partnerID)
}

// WGBoard returns the latest entries on a WG's board.
func WGBoard(db *sql.DB, me, wgID int64) ([]Message, error) {
	return queryMessages(db, me, `
		SELECT m.id, m.sender_id, c.name, m.body, m.created_at FROM messages m JOIN characters c ON c.id = m.sender_id
		JOIN users u ON u.id = c.user_id AND u.banned = FALSE
		WHERE m.wg_id = ? ORDER BY m.id DESC LIMIT 30`, wgID)
}

func queryMessages(db *sql.DB, me int64, query string, args ...any) (out []Message, retErr error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &retErr)
	for rows.Next() {
		var m Message
		var at time.Time
		if err := rows.Scan(&m.ID, &m.SenderID, &m.Sender, &m.Body, &at); err != nil {
			return nil, err
		}
		m.At = formatStamp(at)
		m.Mine = m.SenderID == me
		out = append(out, m)
	}
	return out, rows.Err()
}

// UnreadMessages counts for the badge in the menu.
func UnreadMessages(db *sql.DB, characterID int64) (n int, err error) {
	err = db.QueryRow(`
		SELECT COUNT(*) FROM messages m JOIN characters c ON c.id = m.sender_id
		JOIN users u ON u.id = c.user_id AND u.banned = FALSE
		WHERE m.recipient_id = ? AND m.read = FALSE`, characterID).Scan(&n)
	return n, err
}

func isBlocked(q rowQuerier, by, who int64) (blocked bool, err error) {
	err = q.QueryRow(`SELECT EXISTS(SELECT 1 FROM blocks WHERE character_id = ? AND blocked_id = ?)`, by, who).Scan(&blocked)
	return blocked, err
}

// SetBlocked stops or allows private messages from another player.
func SetBlocked(db *sql.DB, me, other int64, blocked bool) error {
	query := `DELETE FROM blocks WHERE character_id = ? AND blocked_id = ?`
	if blocked {
		query = `INSERT OR IGNORE INTO blocks (character_id, blocked_id) VALUES (?, ?)`
	}
	_, err := db.Exec(query, me, other)
	return err
}

// Report files a complaint. With a message id the text is copied, provided the
// reporter could actually read that message; otherwise it is about the profile.
func Report(db *sql.DB, me, target Character, messageID int64, now time.Time) (string, error) {
	body := "Profil: " + target.Name
	if messageID != 0 {
		err := db.QueryRow(
			`SELECT body FROM messages WHERE id = ?1 AND sender_id = ?2 AND (recipient_id = ?3 OR (wg_id IS NOT NULL AND wg_id = ?4))`,
			messageID, target.ID, me.ID, me.WGID).Scan(&body)
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrCharacterNotFound
		}
		if err != nil {
			return "", err
		}
	}
	_, err := db.Exec(`INSERT INTO reports (reporter_id, target_id, body, created_at) VALUES (?, ?, ?, ?)`,
		me.ID, target.ID, body, dbTime(now))
	return body, err
}
