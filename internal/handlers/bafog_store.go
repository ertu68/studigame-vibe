package handlers

import (
	"database/sql"
	"time"

	"studigame/internal/game"
	"studigame/internal/web"
)

// parseNextAt turns a nullable DATETIME TEXT column into *time.Time,
// nil when unset.
func parseNextAt(s sql.NullString) *time.Time {
	if !s.Valid || s.String == "" {
		return nil
	}
	// DATETIME is stored in UTC; parsing with time.RFC3339Nano recovers it.
	t, err := time.Parse(time.RFC3339Nano, s.String)
	if err != nil {
		return nil
	}
	return &t
}

// CollectBafog pays out every due period of passive Förderung into the
// container, overflowing to charity like any other income. It returns nil when
// nothing is due (disabled or not yet reached a payout). Booking, ledger and
// the payout pointer move in one transaction so a reload cannot double-pay.
func CollectBafog(db *sql.DB, char Character, now time.Time) (retSummary *ActionSummary, retErr error) {
	if char.BafogNextAt == nil {
		return nil, nil
	}
	periods := game.BafogPeriodsElapsed(*char.BafogNextAt, now)
	if periods == 0 {
		return nil, nil
	}

	payout := periods * game.BafogPayoutCents
	nextAt := game.BafogNextAfter(*char.BafogNextAt, game.BafogFullPeriods(*char.BafogNextAt, now))

	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer rollback(tx, &retErr)

	// Moving the pointer is the claim: if a concurrent request settled first
	// (or BAföG was cancelled), it no longer matches and nothing is booked. The
	// money itself goes through bookIncome, which reads the live balance.
	res, err := tx.Exec(
		`UPDATE characters SET bafog_next_at = ? WHERE id = ? AND bafog_next_at = ?`,
		nextAt.UTC().Format(time.RFC3339Nano), char.ID, char.BafogNextAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return nil, err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return nil, err
	}
	donated, err := bookIncome(tx, char, payout, "bafog", nil)
	if err != nil {
		return nil, err
	}
	detail := web.FormatCents(payout) + " überwiesen." + overflowText(donated)
	if err := addEvent(tx, char.ID, "BAföG eingegangen", detail, now); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &ActionSummary{
		Title:       "BAföG eingegangen",
		Detail:      detail,
		Donated:     web.FormatCents(donated),
		HasDonation: donated > 0,
	}, nil
}

// SetBafog toggles passive Förderung. Applying anchors the payout cadence at
// now, so the first payout lands one BafogPeriod later. Cancelling stops future
// payouts without clawing back what arrived.
func SetBafog(db *sql.DB, char Character, enabled bool, now time.Time) (Character, error) {
	if enabled == (char.BafogNextAt != nil) {
		return char, nil
	}

	var nextAt *time.Time
	if enabled {
		t := now
		nextAt = &t
	}
	_, err := db.Exec(
		`UPDATE characters SET bafog_next_at = ? WHERE id = ?`,
		nullableNext(nextAt), char.ID,
	)
	if err != nil {
		return char, err
	}
	char.BafogNextAt = nextAt
	return char, nil
}

// nullableNext encodes a possibly-nil pointer for the DATETIME column, in UTC.
func nullableNext(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(time.RFC3339Nano)
}
