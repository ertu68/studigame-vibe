package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"studigame/internal/game"
)

var (
	ErrWGNotFound  = errors.New("wg not found")
	ErrWGNameTaken = errors.New("wg name taken")
	ErrWGFull      = errors.New("wg is full, closed or you already live somewhere")
	ErrNotFounder  = errors.New("only the main tenant can do that")
	ErrInWG        = errors.New("already in a wg")
	ErrBadAmount   = errors.New("invalid amount")
	ErrWGMaxLevel  = errors.New("upgrade already at max level")
)

// WG is a flat share, the game's guild.
type WG struct {
	ID        int64
	Name      string
	FounderID int64
	Open      bool
	CashCents int
	Levels    WGLevels
	Members   int
	Points    int // ECTS of all members in hundredths, finished degrees included
}

// WGLevels maps an upgrade slug to its level.
type WGLevels map[string]int

func (l WGLevels) percent(slug string) int {
	return l[slug] * game.WGUpgradeBySlug(slug).PerLevel
}

func (l WGLevels) factor(slug string) float64 {
	return 1 + float64(l.percent(slug))/100
}

// wgLevels loads the shared equipment; without a WG everything is level 0.
func wgLevels(q rowQuerier, wgID int64) (WGLevels, error) {
	if wgID == 0 {
		return WGLevels{}, nil
	}
	var router, shelf, coffee int
	err := q.QueryRow(`SELECT router, shelf, coffee FROM wgs WHERE id = ?`, wgID).Scan(&router, &shelf, &coffee)
	if errors.Is(err, sql.ErrNoRows) {
		return WGLevels{}, nil
	}
	return WGLevels{"router": router, "shelf": shelf, "coffee": coffee}, err
}

const wgSelect = `
	SELECT w.id, w.name, COALESCE(w.founder_id, 0), w.open, w.cash_cents, w.router, w.shelf, w.coffee,
	       COUNT(c.id), COALESCE(SUM(c.degrees * 18000 + c.ects_cents), 0) AS points
	FROM wgs w LEFT JOIN characters c ON c.wg_id = w.id `

// WGByID loads one WG of the given edition.
func WGByID(db *sql.DB, id, editionID int64) (WG, error) {
	list, err := queryWGs(db, wgSelect+`WHERE w.id = ? AND w.edition_id = ? GROUP BY w.id`, id, editionID)
	if err != nil {
		return WG{}, err
	}
	if len(list) == 0 {
		return WG{}, ErrWGNotFound
	}
	return list[0], nil
}

// OpenWGs lists the flats with a free room.
func OpenWGs(db *sql.DB, editionID int64, limit int) ([]WG, error) {
	return queryWGs(db, wgSelect+`WHERE w.edition_id = ? AND w.open = TRUE GROUP BY w.id
		HAVING COUNT(c.id) < ? ORDER BY points DESC, w.id LIMIT ?`, editionID, game.WGMaxMembers, limit)
}

// TopWGs is the WG highscore.
func TopWGs(db *sql.DB, editionID int64, limit int) ([]WG, error) {
	return queryWGs(db, wgSelect+`WHERE w.edition_id = ? GROUP BY w.id ORDER BY points DESC, w.id LIMIT ?`, editionID, limit)
}

func queryWGs(db *sql.DB, query string, args ...any) (out []WG, retErr error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &retErr)
	for rows.Next() {
		var w WG
		var router, shelf, coffee int
		if err := rows.Scan(&w.ID, &w.Name, &w.FounderID, &w.Open, &w.CashCents, &router, &shelf, &coffee, &w.Members, &w.Points); err != nil {
			return nil, err
		}
		w.Levels = WGLevels{"router": router, "shelf": shelf, "coffee": coffee}
		out = append(out, w)
	}
	return out, rows.Err()
}

// FoundWG pays the deposit and moves the founder in.
func FoundWG(db *sql.DB, char Character, name string, now time.Time) (retErr error) {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer rollback(tx, &retErr)
	res, err := tx.Exec(`INSERT INTO wgs (edition_id, name, founder_id) VALUES (?, ?, ?)`, char.EditionID, strings.TrimSpace(name), char.ID)
	if isUniqueViolation(err) {
		return ErrWGNameTaken
	}
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	moved, err := tx.Exec(`UPDATE characters SET wg_id = ?, wg_joined_at = ? WHERE id = ? AND wg_id IS NULL`, id, dbTime(now), char.ID)
	if err != nil {
		return err
	}
	if n, err := moved.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrInWG)
	}
	if _, err := postMoney(tx, char.ID, -game.WGFoundCostCents, "wg_found", id); err != nil {
		return err
	}
	return tx.Commit()
}

// JoinWG moves a character in. All conditions sit in the UPDATE, so two people
// cannot take the last room.
func JoinWG(db *sql.DB, char Character, wgID int64, now time.Time) error {
	res, err := db.Exec(
		`UPDATE characters SET wg_id = ?1, wg_joined_at = ?2
		 WHERE id = ?3 AND wg_id IS NULL
		   AND EXISTS(SELECT 1 FROM wgs WHERE id = ?1 AND edition_id = ?4 AND open = TRUE)
		   AND (SELECT COUNT(*) FROM characters WHERE wg_id = ?1) < ?5`,
		wgID, dbTime(now), char.ID, char.EditionID, game.WGMaxMembers)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrWGFull)
	}
	return nil
}

// leaveWG moves a character out. The longest-standing member inherits the
// lease; an empty flat is given up.
func leaveWG(tx *sql.Tx, characterID int64) error {
	var wgID int64
	if err := tx.QueryRow(`SELECT COALESCE(wg_id, 0) FROM characters WHERE id = ?`, characterID).Scan(&wgID); err != nil {
		return err
	}
	if wgID == 0 {
		return nil
	}
	if _, err := tx.Exec(`UPDATE characters SET wg_id = NULL, wg_joined_at = NULL WHERE id = ?`, characterID); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`UPDATE wgs SET founder_id = (SELECT id FROM characters WHERE wg_id = ?1 ORDER BY wg_joined_at, id LIMIT 1)
		 WHERE id = ?1 AND founder_id = ?2`, wgID, characterID); err != nil {
		return err
	}
	_, err := tx.Exec(`DELETE FROM wgs WHERE id = ?1 AND NOT EXISTS (SELECT 1 FROM characters WHERE wg_id = ?1)`, wgID)
	return err
}

// LeaveWG moves the player out.
func LeaveWG(db *sql.DB, char Character) (retErr error) {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer rollback(tx, &retErr)
	if err := leaveWG(tx, char.ID); err != nil {
		return err
	}
	return tx.Commit()
}

// KickFromWG lets the main tenant throw someone out.
func KickFromWG(db *sql.DB, founder Character, memberID int64, now time.Time) (retErr error) {
	if memberID == founder.ID {
		return ErrNotFounder
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer rollback(tx, &retErr)
	var allowed bool
	if err := tx.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM wgs w JOIN characters c ON c.wg_id = w.id WHERE w.founder_id = ? AND c.id = ?)`,
		founder.ID, memberID).Scan(&allowed); err != nil {
		return err
	}
	if !allowed {
		return ErrNotFounder
	}
	if err := leaveWG(tx, memberID); err != nil {
		return err
	}
	if err := addEvent(tx, memberID, "Aus der WG geflogen", founder.Name+" hat dir das Zimmer gekündigt.", now); err != nil {
		return err
	}
	return tx.Commit()
}

// SetWGOpen decides whether anyone may move in.
func SetWGOpen(db *sql.DB, founder Character, open bool) error {
	res, err := db.Exec(`UPDATE wgs SET open = ? WHERE id = ? AND founder_id = ?`, open, founder.WGID, founder.ID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrNotFounder)
	}
	return nil
}

// DepositWG moves money from the player into the shared cash box. There is no
// way back out, see the note in game/wg.go.
func DepositWG(db *sql.DB, char Character, cents int) (retErr error) {
	if cents <= 0 {
		return ErrBadAmount
	}
	if char.WGID == 0 {
		return ErrWGNotFound
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer rollback(tx, &retErr)
	// The player may have moved out since char was loaded.
	res, err := tx.Exec(
		`UPDATE wgs SET cash_cents = cash_cents + ?1
		 WHERE id = ?2 AND EXISTS(SELECT 1 FROM characters WHERE id = ?3 AND wg_id = ?2)`, cents, char.WGID, char.ID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrWGNotFound)
	}
	if _, err := postMoney(tx, char.ID, -cents, "wg_deposit", char.WGID); err != nil {
		return err
	}
	return tx.Commit()
}

// BuyWGUpgrade spends the shared cash. Every member may do it: it only ever
// benefits everyone, and a WG must not stall when its founder is on holiday.
func BuyWGUpgrade(db *sql.DB, char Character, slug string, now time.Time) (retErr error) {
	upgrade := game.WGUpgradeBySlug(slug)
	if upgrade == nil || char.WGID == 0 {
		return ErrWGNotFound
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer rollback(tx, &retErr)
	levels, err := wgLevels(tx, char.WGID)
	if err != nil {
		return err
	}
	level := levels[slug]
	if level >= game.WGMaxLevel {
		return ErrWGMaxLevel
	}
	cost := game.WGUpgradeCostCents(level)
	// #nosec G202 G701 -- Slug is a column name from the fixed catalogue, never user input.
	res, err := tx.Exec(
		`UPDATE wgs SET cash_cents = cash_cents - ?1, `+upgrade.Slug+` = `+upgrade.Slug+` + 1
		 WHERE id = ?2 AND cash_cents >= ?1`, cost, char.WGID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrNotEnoughMoney)
	}
	if err := insertWGMessage(tx, char, fmt.Sprintf("%s ist jetzt Stufe %d.", upgrade.Name, level+1), now); err != nil {
		return err
	}
	return tx.Commit()
}
