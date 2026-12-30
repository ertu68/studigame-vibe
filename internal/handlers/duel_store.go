package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"studigame/internal/game"
	"studigame/internal/web"
)

var (
	ErrDuelSelf      = errors.New("cannot challenge yourself")
	ErrDuelProtected = errors.New("freshmen are protected")
	ErrDuelSameWG    = errors.New("flatmates do not compete")
	ErrDuelCooldown  = errors.New("target was challenged recently")
	ErrDuelTired     = errors.New("not enough mood to challenge")
	ErrDuelBroke     = errors.New("challenger has nothing to lose")
)

// duelBlocked checks everything that can be checked up front. The profile page
// uses it to explain why the button is off.
func duelBlocked(q rowQuerier, me, other Character, now time.Time) error {
	switch {
	case me.ID == other.ID:
		return ErrDuelSelf
	case me.EditionID != other.EditionID:
		return ErrCharacterNotFound
	case game.DuelProtected(me.ECTSCents, me.Degrees), game.DuelProtected(other.ECTSCents, other.Degrees):
		return ErrDuelProtected
	case me.WGID != 0 && me.WGID == other.WGID:
		return ErrDuelSameWG
	case me.Mood < game.DuelMoodCost:
		return ErrDuelTired
	case me.MoneyCents < game.DuelMinCashCents:
		return ErrDuelBroke
	}
	var recent bool
	if err := q.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM duels WHERE created_at > ?3 AND
		          ((challenger_id = ?1 AND defender_id = ?2) OR (challenger_id = ?2 AND defender_id = ?1)))
		     OR EXISTS(SELECT 1 FROM duels WHERE defender_id = ?2 AND created_at > ?4)`,
		me.ID, other.ID, dbTime(now.Add(-game.DuelPairCooldown)), dbTime(now.Add(-game.DuelShield)),
	).Scan(&recent); err != nil {
		return err
	}
	if recent {
		return ErrDuelCooldown
	}
	return nil
}

// Duel settles a challenge at once: one roll, the loser pays the stake.
func Duel(db *sql.DB, me, other Character, roll float64, now time.Time) (won bool, retErr error) {
	// Loaded before the transaction: there is only one database connection.
	mine, err := SkillLevels(db, me.ID)
	if err != nil {
		return false, err
	}
	theirs, err := SkillLevels(db, other.ID)
	if err != nil {
		return false, err
	}
	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	defer rollback(tx, &retErr)

	if me.MoneyCents, err = moneyOf(tx, me.ID); err != nil {
		return false, err
	}
	if err := duelBlocked(tx, me, other, now); err != nil {
		return false, err
	}

	chance := game.DuelWinChance(
		game.DuelStrength(mine["auftreten"], mine["konzentration"], me.Mood, me.SubjectName),
		game.DuelStrength(theirs["auftreten"], theirs["konzentration"], other.Mood, other.SubjectName))
	won = roll < chance
	winner, loser := me, other
	if !won {
		winner, loser = other, me
	}
	loserCash, err := moneyOf(tx, loser.ID)
	if err != nil {
		return false, err
	}
	stake := game.DuelStake(loserCash)
	res, err := tx.Exec(
		`INSERT INTO duels (challenger_id, defender_id, won, stake_cents, created_at) VALUES (?, ?, ?, ?, ?)`,
		me.ID, other.ID, won, stake, dbTime(now))
	if err != nil {
		return false, err
	}
	duelID, err := res.LastInsertId()
	if err != nil {
		return false, err
	}
	overflow := ""
	if stake > 0 {
		if _, err := postMoney(tx, loser.ID, -stake, "duel", duelID); err != nil {
			return false, err
		}
		donated, err := bookIncome(tx, winner, stake, "duel", duelID)
		if err != nil {
			return false, err
		}
		overflow = overflowText(donated)
	}
	if _, err := tx.Exec(`UPDATE characters SET mood = MAX(0, mood - ?) WHERE id = ?`, game.DuelMoodCost, me.ID); err != nil {
		return false, err
	}
	amount := web.FormatCents(stake)
	if err := addEvent(tx, winner.ID, "Notenvergleich gewonnen",
		fmt.Sprintf("%s hatte die schlechtere Note und zahlt %s.", loser.Name, amount)+overflow, now); err != nil {
		return false, err
	}
	if err := addEvent(tx, loser.ID, "Notenvergleich verloren",
		fmt.Sprintf("%s war besser. Das kostet dich %s.", winner.Name, amount), now); err != nil {
		return false, err
	}
	return won, tx.Commit()
}
