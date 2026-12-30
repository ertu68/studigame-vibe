package game

import "time"

// Notenkonkurrenz: two students compare grades, the loser pays. Both sides risk
// the same share, so a challenge is a bet and not a raid.
const (
	DuelStakePercent  = 10
	DuelMaxStakeCents = 5000 // 50 €
	DuelMinCashCents  = 1000 // the challenger must have something to lose
	DuelMoodCost      = 10

	// DuelPairCooldown is how long the same two players are off limits.
	DuelPairCooldown = 24 * time.Hour
	// DuelShield protects whoever was just challenged, by anyone.
	DuelShield = 8 * time.Hour
)

// DuelStrength combines the two academic skills, the subject and the mood.
func DuelStrength(auftreten, konzentration, mood int, subject string) int {
	return auftreten + konzentration + mood/20 + subjectDuelBonus(subject)
}

// DuelWinChance is the challenger's chance, never a sure thing either way.
func DuelWinChance(challenger, defender int) float64 {
	return min(0.8, max(0.2, 0.5+0.03*float64(challenger-defender)))
}

// DuelStake is what the loser pays from the cash at hand.
func DuelStake(loserCash int) int {
	return min(loserCash*DuelStakePercent/100, DuelMaxStakeCents)
}

// DuelProtected reports whether a character is still a freshman. Freshmen can
// neither challenge nor be challenged.
func DuelProtected(ectsCents, degrees int) bool {
	return degrees == 0 && ectsCents < SemesterECTSCents
}
