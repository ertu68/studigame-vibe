package game

import "time"

// ECTSParams are the inputs to a finished study session.
type ECTSParams struct {
	Duration    time.Duration
	Mood        int     // 0-100, tired characters earn fewer points
	SkillFactor float64 // all multiplicative bonuses; 0 (unset) means 1.0
}

// ECTSOutcome is what a finished study session produced.
type ECTSOutcome struct {
	ECTSPoints float64 // Decimal ECTS (e.g. 1.5 for half credit)
	Grade      string  // German grade "1,0" to "4,0", flavour for the roll
	MoodDelta  int
}

// BaseECTSPerHour is the ECTS rate for a rested character. A degree is 180
// ECTS; TestPacing plays a whole one with this rate.
const BaseECTSPerHour = 1.0

// grades from worst to best; the roll picks one.
var grades = []string{"4,0", "3,7", "3,3", "3,0", "2,7", "2,3", "2,0", "1,7", "1,3", "1,0"}

// ResolveKlausur computes the outcome of a finished study session. Mood scales
// between 60 % and 100 %, the exam grade (roll in [0,1)) swings it by ±20 %.
func ResolveKlausur(p ECTSParams, roll float64) ECTSOutcome {
	moodFactor := 0.6 + 0.4*clamp01(float64(p.Mood)/100)
	luckFactor := 0.8 + 0.4*clamp01(roll)
	return ECTSOutcome{
		ECTSPoints: BaseECTSPerHour * p.Duration.Hours() * moodFactor * luckFactor * gearRatio(p.SkillFactor),
		Grade:      grades[clampInt(int(roll*float64(len(grades))), 0, len(grades)-1)],
		MoodDelta:  moodCost(p.Duration),
	}
}
