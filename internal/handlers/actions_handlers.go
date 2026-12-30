package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"studigame/internal/game"
	"studigame/internal/web"
)

// ShiftOption is one button: a length and what an average shift would bring.
type ShiftOption struct {
	Seconds  int
	Label    string
	Estimate string
	Overflow bool // more than fits into the container
}

// shiftOptions estimates every length with the same code that settles a shift,
// at a middling roll, so the numbers cannot drift apart from the rules.
func shiftOptions(db *sql.DB, char Character, kind string, room int, now time.Time) ([]ShiftOption, error) {
	p, err := newShift(db, char, kind, now)
	if err != nil {
		return nil, err
	}
	out := make([]ShiftOption, 0, len(game.CollectDurations))
	for _, length := range game.CollectDurations {
		p.DurationSeconds = int(length.Seconds())
		o, err := resolveOutcome(kind, p, 0.5)
		if err != nil {
			return nil, err
		}
		option := ShiftOption{Seconds: p.DurationSeconds, Label: formatDuration(length), Estimate: web.FormatCents(o.EarningsCents), Overflow: o.EarningsCents > room}
		if kind == "klausur" {
			option.Estimate = web.FormatECTS(o.ECTSCents) + " ECTS"
		}
		out = append(out, option)
	}
	return out, nil
}

// WorkRow is one way to earn money.
type WorkRow struct {
	Kind, Title, Place, Text string
	Options                  []ShiftOption
}

// Work shows the three ways to earn money, or the running shift.
func (d *Deps) Work(char Character, w http.ResponseWriter, r *http.Request) {
	d.render(w, r, char, "actions.html", func(data map[string]any) error {
		now := d.now()
		deposit := game.DepositCents(now.In(gameLocation).Weekday())
		wage := game.JobRate(game.SemestersDone(char.ECTSCents))
		rows := []WorkRow{
			{Kind: "collect", Title: "Leergut sammeln", Place: "Mensa-Hinterhof",
				Text: "Pfandkurs heute: " + strconv.Itoa(deposit) + " Cent. Kurze Runden lohnen sich mehr, die guten Flaschen sind zuerst weg. Glück spielt mit."},
			{Kind: "job", Title: "Werkstudenten-Job", Place: "Campus-Bibliothek",
				Text: "Tarif in deinem Semester: " + web.FormatCents(wage) + " die Stunde. Kein Glück, kein Pech, gut für die Nacht."},
			{Kind: "crime", Title: "Nebenverdienst", Place: "Kneipenviertel",
				Text: "Hausarbeiten schreiben, für andere. " + strconv.Itoa(int(game.CrimeCatchChance*100)) + " % fliegen auf: dann gibt es nur ein Viertel, und die Laune leidet doppelt."},
		}
		for i := range rows {
			options, err := shiftOptions(d.DB, char, rows[i].Kind, data["Room"].(int), now)
			if err != nil {
				return err
			}
			rows[i].Options = options
		}
		data["Rows"] = rows
		return nil
	})
}

// Study is the road to the degree: semesters, learning, thesis.
func (d *Deps) Study(char Character, w http.ResponseWriter, r *http.Request) {
	d.render(w, r, char, "klausur.html", func(data map[string]any) error {
		options, err := shiftOptions(d.DB, char, "klausur", 0, d.now())
		if err != nil {
			return err
		}
		subjects, err := ActiveSubjects(d.DB, char.EditionID)
		if err != nil {
			return err
		}
		type semester struct {
			Number  int
			Percent int
		}
		var semesters []semester
		for n := 1; n <= game.SemestersPerRun; n++ {
			have := min(max(char.ECTSCents-(n-1)*game.SemesterECTSCents, 0), game.SemesterECTSCents)
			semesters = append(semesters, semester{n, have * 100 / game.SemesterECTSCents})
		}
		data["Options"] = options
		data["Semesters"] = semesters
		data["Ready"] = char.ECTSCents >= game.DegreeECTSCents
		data["Thesis"] = game.ThesisCostCents
		data["NextTitle"] = game.DegreeTitle(char.Degrees + 1)
		data["Bonus"] = game.DegreeBonusPercent
		data["Subjects"] = subjects
		data["Perks"] = game.SubjectPerks
		return nil
	})
}

// StartShift begins work or study; "kind" picks which.
func (d *Deps) StartShift(char Character, w http.ResponseWriter, r *http.Request) {
	kind := r.FormValue("kind")
	page := "/actions"
	switch kind {
	case "klausur":
		page = "/klausur"
		if char.ECTSCents >= game.DegreeECTSCents {
			d.back(w, r, char, page, "Du hast alle Punkte. Jetzt nicht drücken, sondern abgeben.")
			return
		}
	case "collect", "job", "crime":
	default:
		d.back(w, r, char, page, "Diese Arbeit gibt es nicht.")
		return
	}
	seconds, _ := strconv.Atoi(r.FormValue("duration")) // 0 is rejected as an unknown length
	err := StartAction(d.DB, char, kind, time.Duration(seconds)*time.Second, d.now())
	switch {
	case errors.Is(err, ErrInvalidShift):
		d.back(w, r, char, page, "Diese Schichtlänge gibt es nicht.")
	case errors.Is(err, ErrActionRunning):
		d.back(w, r, char, page, "Eins nach dem anderen. Du bist noch beschäftigt.")
	case err != nil:
		d.fail(w, r, err)
	default:
		d.back(w, r, char, page, "")
	}
}

// AbortShift drops the running shift without pay.
func (d *Deps) AbortShift(char Character, w http.ResponseWriter, r *http.Request) {
	err := AbortAction(d.DB, char, d.now())
	if err != nil && !errors.Is(err, ErrNoOpenAction) {
		d.fail(w, r, err)
		return
	}
	d.back(w, r, char, "/dashboard", "Abgebrochen. Geld gibt es dafür nicht.")
}

// Graduate hands in the thesis and starts the next degree.
func (d *Deps) Graduate(char Character, w http.ResponseWriter, r *http.Request) {
	subjectID, _ := strconv.ParseInt(r.FormValue("subject"), 10, 64)
	err := Graduate(d.DB, char, subjectID, d.now())
	switch {
	case errors.Is(err, ErrNotEnoughECTS):
		d.back(w, r, char, "/klausur", "Dafür fehlen noch ECTS.")
	case errors.Is(err, ErrNotEnoughMoney):
		d.back(w, r, char, "/klausur", "Druck und Bindung kosten "+web.FormatCents(game.ThesisCostCents)+". So viel hast du nicht.")
	case errors.Is(err, ErrActionRunning):
		d.back(w, r, char, "/klausur", "Bring erst zu Ende, was du gerade machst.")
	case errors.Is(err, ErrSubjectNotFound):
		d.back(w, r, char, "/klausur", "Bitte wähle ein Studienfach.")
	case err != nil:
		d.fail(w, r, err)
	default:
		d.back(w, r, char, "/dashboard", "")
	}
}
