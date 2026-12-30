package handlers

import (
	"database/sql"
	"errors"
	"fmt"

	"studigame/internal/game"
	"studigame/internal/web"
)

// moneyOf reads the current balance inside a transaction. Handlers carry a
// Character loaded before the transaction; never book from its MoneyCents.
func moneyOf(tx *sql.Tx, characterID int64) (int, error) {
	var cents int
	err := tx.QueryRow(`SELECT money_cents FROM characters WHERE id = ?`, characterID).Scan(&cents)
	return cents, err
}

// postMoney is the one way money moves: a relative UPDATE (never a stale
// absolute value, so overlapping requests cannot overwrite each other) plus the
// ledger row, in the caller's transaction. A debit that would go below zero
// returns ErrNotEnoughMoney and books nothing. Returns the new balance.
func postMoney(tx *sql.Tx, characterID int64, delta int, reason string, refID any) (int, error) {
	var balance int
	err := tx.QueryRow(
		`UPDATE characters SET money_cents = money_cents + ?1
		 WHERE id = ?2 AND money_cents + ?1 >= 0 RETURNING money_cents`,
		delta, characterID,
	).Scan(&balance)
	if err == sql.ErrNoRows {
		return 0, ErrNotEnoughMoney
	}
	if err != nil {
		return 0, fmt.Errorf("post money: %w", err)
	}
	if _, err := tx.Exec(
		`INSERT INTO ledger (character_id, delta_cents, balance_after, reason, ref_id)
		 VALUES (?, ?, ?, ?, ?)`,
		characterID, delta, balance, reason, refID,
	); err != nil {
		return 0, fmt.Errorf("post ledger: %w", err)
	}
	return balance, nil
}

// bookIncome puts earnings into the container and sends the overflow to the
// charity pool. Every kind of income goes through here. It returns the
// overflow, so callers can tell the player.
func bookIncome(tx *sql.Tx, char Character, cents int, reason string, refID any) (donated int, err error) {
	if cents <= 0 {
		return 0, nil
	}
	money, err := moneyOf(tx, char.ID)
	if err != nil {
		return 0, err
	}
	capacity, err := capacityOf(tx, char)
	if err != nil {
		return 0, err
	}
	kept, donated := game.SplitAtCapacity(money, cents, capacity)
	if kept > 0 {
		if _, err := postMoney(tx, char.ID, kept, reason, refID); err != nil {
			return 0, err
		}
	}
	if donated > 0 {
		if _, err := tx.Exec(`UPDATE charity_pool SET cents = cents + ? WHERE edition_id = ?`, donated, char.EditionID); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(`UPDATE characters SET donated_cents = donated_cents + ? WHERE id = ?`, donated, char.ID); err != nil {
			return 0, err
		}
	}
	return donated, nil
}

// overflowText tells the player what bookIncome gave away, as a sentence to
// append to an event.
func overflowText(donated int) string {
	if donated <= 0 {
		return ""
	}
	return " Behälter voll, " + web.FormatCents(donated) + " gingen in den Spendentopf."
}

// rollback is for defer: it undoes an uncommitted transaction and is a no-op
// after Commit.
func rollback(tx *sql.Tx, retErr *error) {
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		*retErr = errors.Join(*retErr, fmt.Errorf("rollback: %w", err))
	}
}

// LedgerRow is one line of the account statement.
type LedgerRow struct {
	At           string
	Reason       string
	DeltaCents   int
	BalanceCents int
}

// ledgerReasons are the German labels for ledger.reason.
// #nosec G101 -- labels, not credentials.
var ledgerReasons = map[string]string{
	"start_capital":     "Startkapital",
	"collect":           "Leergut",
	"job":               "Werkstudenten-Job",
	"crime":             "Nebenverdienst",
	"bafog":             "BAföG",
	"passive_income":    "Nebeneinkünfte",
	"container_upgrade": "Behälter aufgerüstet",
	"skill_train":       "Weiterbildung",
	"skill_refund":      "Weiterbildung abgebrochen",
	"coffee":            "Kaffee",
	"shop_purchase":     "Campus-Shop",
	"duel":              "Notenkonkurrenz",
	"wg_found":          "WG gegründet",
	"wg_deposit":        "In die WG-Kasse",
	"graduation":        "Neuanfang nach dem Abschluss",
}

// Ledger returns the latest bookings of a character.
func Ledger(db *sql.DB, characterID int64, limit int) (out []LedgerRow, retErr error) {
	rows, err := db.Query(
		`SELECT created_at, reason, delta_cents, balance_after FROM ledger
		 WHERE character_id = ? ORDER BY id DESC LIMIT ?`, characterID, limit)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &retErr)
	for rows.Next() {
		var l LedgerRow
		var at sql.NullTime
		if err := rows.Scan(&at, &l.Reason, &l.DeltaCents, &l.BalanceCents); err != nil {
			return nil, err
		}
		l.At = formatStamp(at.Time)
		if label, ok := ledgerReasons[l.Reason]; ok {
			l.Reason = label
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// closeRows is for defer, same idea as rollback.
func closeRows(rows *sql.Rows, retErr *error) {
	if err := rows.Close(); err != nil {
		*retErr = errors.Join(*retErr, fmt.Errorf("close rows: %w", err))
	}
}
