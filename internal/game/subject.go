package game

// Subject effects besides skill prices, one clear reason to pick each one.
// Geisteswissenschaften live in SubjectSkillCostFactor (cheap training).

// SubjectPerks is the one-line pitch per Studienfach for the picker.
var SubjectPerks = map[string]string{
	"Informatik":            "10 % mehr Lohn im Werkstudenten-Job, Konzentration 10 % günstiger.",
	"BWL":                   "Der Geld-Behälter fasst 25 % mehr.",
	"Jura":                  "Klarer Vorteil in der Notenkonkurrenz. Weiterbildungen kosten und dauern 20 % mehr.",
	"Geisteswissenschaften": "Alle Weiterbildungen 20 % günstiger.",
}

// SubjectJobFactor is the wage multiplier of a subject.
func SubjectJobFactor(subject string) float64 {
	if subject == "Informatik" {
		return 1.1
	}
	return 1
}

// SubjectCapacity applies the subject to the container's base capacity.
func SubjectCapacity(subject string, cents int) int {
	if subject == "BWL" {
		return cents * 125 / 100
	}
	return cents
}

// subjectDuelBonus is added to the duel strength.
func subjectDuelBonus(subject string) int {
	if subject == "Jura" {
		return 4
	}
	return 0
}
