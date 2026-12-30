package game

import "time"

// The job wage is steady: no luck, no penalty for long shifts, and it rises with
// every finished semester. That is what ECTS buy during a run.
const (
	JobRatePerHourCents = 900 // 9,00 €/h in the first semester
	JobRaisePerSemester = 100 // +1,00 €/h per finished semester
)

// JobRate is the hourly wage after the given number of finished semesters.
func JobRate(semestersDone int) int {
	return JobRatePerHourCents + JobRaisePerSemester*semestersDone
}

// JobParams are the inputs to a finished job shift.
type JobParams struct {
	Duration    time.Duration
	Mood        int     // 0-100, tired characters earn less
	SkillFactor float64 // all multiplicative bonuses; 0 (unset) means 1.0
	Semesters   int     // finished semesters, each raises the wage
}

// JobOutcome is what a finished job shift produced. Worth noting: unlike
// collecting there is no luck component — the wage is fixed per hour.
type JobOutcome struct {
	EarningsCents int
	MoodDelta     int
}

// ResolveJob computes the outcome of a finished job shift. Mood scales the
// wage between 60 % (exhausted) and 100 % (rested), so the stat gates all
// income, not just bottles.
func ResolveJob(p JobParams) JobOutcome {
	hours := p.Duration.Hours()
	moodFactor := 0.6 + 0.4*clamp01(float64(p.Mood)/100)
	skillFactor := gearRatio(p.SkillFactor)
	earnings := int(float64(JobRate(p.Semesters)) * hours * moodFactor * skillFactor)
	return JobOutcome{
		EarningsCents: earnings,
		MoodDelta:     moodCost(p.Duration),
	}
}
