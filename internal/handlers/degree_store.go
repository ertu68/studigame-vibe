package handlers

import (
	"database/sql"
	"errors"
	"time"

	"studigame/internal/game"
)

var ErrNotEnoughECTS = errors.New("not enough ECTS for the thesis")

// Graduate hands in the thesis: it costs money, needs all credits and no
// running shift. The run starts over with a new subject; skills, WG, donations
// and the permanent bonus stay.
func Graduate(db *sql.DB, char Character, subjectID int64, now time.Time) (retErr error) {
	subject, err := SubjectByID(db, subjectID, char.EditionID)
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer rollback(tx, &retErr)

	var ects, degrees int
	var busy bool
	if err := tx.QueryRow(
		`SELECT ects_cents, degrees,
		        EXISTS(SELECT 1 FROM actions WHERE character_id = c.id AND resolved_at IS NULL)
		 FROM characters c WHERE id = ?`, char.ID,
	).Scan(&ects, &degrees, &busy); err != nil {
		return err
	}
	if ects < game.DegreeECTSCents {
		return ErrNotEnoughECTS
	}
	if busy {
		return ErrActionRunning
	}
	money, err := moneyOf(tx, char.ID)
	if err != nil {
		return err
	}
	if money < game.ThesisCostCents {
		return ErrNotEnoughMoney
	}
	// One booking: the thesis and whatever is left go, the start capital stays.
	if _, err := postMoney(tx, char.ID, startCapital-money, "graduation", nil); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`UPDATE characters SET degrees = degrees + 1, ects_cents = 0, container_level = 0,
		        mood = 100, caffeine_until = NULL, subject_id = ? WHERE id = ?`, subject.ID, char.ID,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM character_items WHERE character_id = ?`, char.ID); err != nil {
		return err
	}
	// A running training carries on, but its refund would smuggle cash into the
	// new run.
	if _, err := tx.Exec(`UPDATE skill_trainings SET cost_cents = 0 WHERE character_id = ?`, char.ID); err != nil {
		return err
	}
	if err := addEvent(tx, char.ID, "Abschluss: "+game.DegreeTitle(degrees+1),
		"Die Urkunde kommt per Post, in sechs bis acht Wochen. Alle Erträge sind ab jetzt dauerhaft höher.", now); err != nil {
		return err
	}
	return tx.Commit()
}
