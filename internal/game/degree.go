package game

// The degree is the goal of a run: 180 ECTS in six semesters, then the thesis.
// Handing it in starts a second degree from zero with a permanent bonus.
// All ECTS amounts are hundredths of a point, like characters.ects_cents.
const (
	SemesterECTSCents = 3000  // 30 ECTS
	DegreeECTSCents   = 18000 // 180 ECTS
	SemestersPerRun   = DegreeECTSCents / SemesterECTSCents

	// ThesisCostCents is printing, binding and the farewell round.
	ThesisCostCents = 25000

	// DegreeBonusPercent is the permanent bonus on all yields per degree.
	DegreeBonusPercent = 10
	maxDegreeBonuses   = 5
)

// SemestersDone is how many semesters the credits cover, 0 to 6.
func SemestersDone(ectsCents int) int {
	return clampInt(ectsCents/SemesterECTSCents, 0, SemestersPerRun)
}

// Semester is the semester a student is currently in, 1 to 6.
func Semester(ectsCents int) int {
	return min(SemestersDone(ectsCents)+1, SemestersPerRun)
}

// AddECTS credits points and stops at a full degree: more is not on offer.
func AddECTS(have, gained int) int {
	return min(have+gained, max(have, DegreeECTSCents))
}

// DegreeFactor is the yield multiplier earned by finished degrees.
func DegreeFactor(degrees int) float64 {
	return 1 + float64(DegreeBonusPercent*min(degrees, maxDegreeBonuses))/100
}

// DegreeTitle is the title shown in front of a name, "" without a degree.
func DegreeTitle(degrees int) string {
	switch {
	case degrees <= 0:
		return ""
	case degrees == 1:
		return "Bachelor"
	case degrees == 2:
		return "Master"
	case degrees == 3:
		return "Dr."
	default:
		return "Prof. Dr."
	}
}
