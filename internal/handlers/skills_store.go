package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"studigame/internal/game"
)

var (
	ErrSkillTrainingRunning = errors.New("a skill is already being trained")
	ErrSkillAtMax           = errors.New("skill already at max level")
	ErrSkillUnknown         = errors.New("unknown skill")
	ErrNoSkillTraining      = errors.New("no active skill training")
)

// SkillTraining is an in-progress level-up.
type SkillTraining struct {
	ID        int64
	Skill     string
	Level     int
	StartedAt time.Time
	EndsAt    time.Time
	CostCents int
}

// SkillLevels returns the current level of every known skill for a character.
// Unknown skills simply have no row and read as 0.
func SkillLevels(db *sql.DB, characterID int64) (levels map[string]int, retErr error) {
	levels = make(map[string]int, len(game.SkillCatalog))
	for _, s := range game.SkillCatalog {
		levels[s.Slug] = 0
	}
	rows, err := db.Query(`SELECT skill, level FROM skills WHERE character_id = ?`, characterID)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &retErr)
	for rows.Next() {
		var slug string
		var level int
		if err := rows.Scan(&slug, &level); err != nil {
			return nil, err
		}
		levels[slug] = level
	}
	return levels, rows.Err()
}

// FindSkillTraining returns the character's active training, if any.
func FindSkillTraining(db *sql.DB, characterID int64) (SkillTraining, error) {
	var t SkillTraining
	err := db.QueryRow(
		`SELECT id, skill, level, started_at, ends_at, cost_cents
		 FROM skill_trainings WHERE character_id = ?`, characterID,
	).Scan(&t.ID, &t.Skill, &t.Level, &t.StartedAt, &t.EndsAt, &t.CostCents)
	if err == sql.ErrNoRows {
		return SkillTraining{}, ErrNoSkillTraining
	}
	return t, err
}

// skillCost is the subject-adjusted price of the next level, 0 at the maximum.
func skillCost(char Character, s game.Skill, level int) int {
	return int(float64(game.SkillCostCents(s, level)) * game.SubjectSkillCostFactor(char.SubjectName, s.Slug))
}

// skillDuration is how long a run started right now would take.
func skillDuration(char Character, levels map[string]int, slug string, now time.Time) time.Duration {
	minutes := game.BoostedSkillTrainingDuration(slug, levels["konzentration"], char.SubjectName, CoffeeBoostActive(char, now))
	return time.Duration(minutes) * time.Minute
}

// StartSkillTraining pays for and books one level-up of a skill, debiting the
// cost up front and recording the run — one transaction, one active training
// per character, so money and level can never disagree. Returns the number of
// minutes the run lasts.
func StartSkillTraining(db *sql.DB, char Character, slug string, now time.Time) (retDuration int, retErr error) {
	skill := game.SkillBySlug(slug)
	if skill == nil {
		return 0, ErrSkillUnknown
	}

	// A due training is settled first, so the player cannot stack two runs
	// and the level read below already includes it.
	if err := ResolveSkillTrainings(db, char.ID, now); err != nil {
		return 0, err
	}
	levels, err := SkillLevels(db, char.ID)
	if err != nil {
		return 0, err
	}
	level := levels[slug]
	if level >= skill.MaxLevel {
		return 0, ErrSkillAtMax
	}

	duration := skillDuration(char, levels, slug, now)
	cost := skillCost(char, *skill, level)
	target := level + 1

	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer rollback(tx, &retErr)

	if _, err := tx.Exec(
		`INSERT INTO skill_trainings (character_id, skill, level, started_at, ends_at, cost_cents)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		char.ID, slug, target, now, now.Add(duration), cost,
	); err != nil {
		if isUniqueViolation(err) {
			return 0, ErrSkillTrainingRunning
		}
		return 0, err
	}
	if _, err := postMoney(tx, char.ID, -cost, "skill_train", char.ID); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(duration.Minutes()), nil
}

// ResolveSkillTrainings bumps the level of every training that is due (money
// is already paid, so completion only writes the level). Called before showing
// the skills page or starting a new run.
func ResolveSkillTrainings(db *sql.DB, characterID int64, now time.Time) (retErr error) {
	rows, err := db.Query(
		`SELECT skill, level FROM skill_trainings WHERE character_id = ? AND ends_at <= ?`,
		characterID, now,
	)
	if err != nil {
		return err
	}
	abort := func(err error) error {
		if closeErr := rows.Close(); closeErr != nil {
			return errors.Join(err, fmt.Errorf("close due skill trainings: %w", closeErr))
		}
		return err
	}
	var due []struct {
		skill string
		level int
	}
	for rows.Next() {
		var d struct {
			skill string
			level int
		}
		if err := rows.Scan(&d.skill, &d.level); err != nil {
			return abort(err)
		}
		due = append(due, d)
	}
	if err := rows.Err(); err != nil {
		return abort(err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close due skill trainings: %w", err)
	}
	if len(due) == 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer rollback(tx, &retErr)
	for _, d := range due {
		if _, err := tx.Exec(
			`INSERT INTO skills (character_id, skill, level) VALUES (?, ?, ?)
			 ON CONFLICT(character_id, skill) DO UPDATE SET level = excluded.level`,
			characterID, d.skill, d.level,
		); err != nil {
			return err
		}
		name := d.skill
		if s := game.SkillBySlug(d.skill); s != nil {
			name = s.Name
		}
		if err := addEvent(tx, characterID, "Weiterbildung abgeschlossen", fmt.Sprintf("%s ist jetzt Stufe %d.", name, d.level), now); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM skill_trainings WHERE character_id = ? AND ends_at <= ?`, characterID, now); err != nil {
		return err
	}
	return tx.Commit()
}

// CancelSkillTraining aborts a run and refunds 80 % (plan §1.3) of its cost.
// It returns the refunded amount.
func CancelSkillTraining(db *sql.DB, char Character, id int64) (retRefund int, retErr error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer rollback(tx, &retErr)

	// DELETE ... RETURNING is the claim: a second cancel finds no row and
	// cannot refund twice.
	var cost int
	err = tx.QueryRow(
		`DELETE FROM skill_trainings WHERE id = ? AND character_id = ? RETURNING cost_cents`,
		id, char.ID,
	).Scan(&cost)
	if err == sql.ErrNoRows {
		return 0, ErrNoSkillTraining
	}
	if err != nil {
		return 0, err
	}

	refund := cost * 80 / 100
	if _, err := postMoney(tx, char.ID, refund, "skill_refund", id); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return refund, nil
}
