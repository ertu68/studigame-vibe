package handlers

import (
	"errors"
	"net/http"

	"studigame/internal/game"
)

// Step is one line of the freshman checklist.
type Step struct {
	Text string
	Path string
	Done bool
}

// firstSteps derives the checklist from the state, nothing is stored for it.
// It disappears once everything is done.
func (d *Deps) firstSteps(char Character) ([]Step, error) {
	var worked, trained bool
	if err := d.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM actions WHERE character_id = ?1 AND resolved_at IS NOT NULL AND kind <> 'klausur'),
		        EXISTS(SELECT 1 FROM skills WHERE character_id = ?1) OR EXISTS(SELECT 1 FROM skill_trainings WHERE character_id = ?1)`,
		char.ID).Scan(&worked, &trained); err != nil {
		return nil, err
	}
	steps := []Step{
		{"BAföG beantragen, das kostet nichts", "/dashboard#bafoeg", char.BafogNextAt != nil},
		{"Eine Schicht Leergut sammeln", "/actions", worked},
		{"Größeren Geld-Behälter kaufen, sonst läuft er über", "/dashboard#behaelter", char.ContainerLevel > 0},
		{"Zum ersten Mal lernen", "/klausur", char.ECTSCents > 0},
		{"Eine Weiterbildung anfangen", "/skills", trained},
		{"In eine WG ziehen", "/wg", char.WGID != 0},
	}
	for _, s := range steps {
		if !s.Done && char.Degrees == 0 {
			return steps, nil
		}
	}
	return nil, nil
}

// Dashboard is the overview: progress, next steps, container, BAföG, log.
func (d *Deps) Dashboard(char Character, w http.ResponseWriter, r *http.Request) {
	d.render(w, r, char, "dashboard.html", func(data map[string]any) error {
		steps, err := d.firstSteps(char)
		if err != nil {
			return err
		}
		events, err := RecentEvents(d.DB, char.ID, 12)
		if err != nil {
			return err
		}
		rank, err := StudyRank(d.DB, char)
		if err != nil {
			return err
		}
		pool, err := CharityPool(d.DB, char.EditionID)
		if err != nil {
			return err
		}
		data["Steps"] = steps
		data["Events"] = events
		data["Rank"] = rank
		data["Pool"] = pool
		data["BafogPayout"] = game.BafogPayoutCents
		if char.BafogNextAt != nil {
			data["BafogAt"] = formatClock(char.BafogNextAt.Add(game.BafogPeriod))
		}
		if char.ContainerLevel < game.MaxContainerLevel {
			data["UpgradeName"] = game.ContainerLevelName(char.ContainerLevel + 1)
			data["UpgradeCapacity"] = game.SubjectCapacity(char.SubjectName, game.ContainerCapacity(char.ContainerLevel+1))
			data["UpgradeCost"] = game.UpgradeCostCents(char.ContainerLevel, game.ContainerUpgradeBaseCents)
		}
		return nil
	})
}

// Statement lists the latest bookings.
func (d *Deps) Statement(char Character, w http.ResponseWriter, r *http.Request) {
	d.render(w, r, char, "statement.html", func(data map[string]any) error {
		rows, err := Ledger(d.DB, char.ID, 50)
		data["Ledger"] = rows
		return err
	})
}

// ContainerUpgrade buys the next container tier.
func (d *Deps) ContainerUpgrade(char Character, w http.ResponseWriter, r *http.Request) {
	refreshed, err := UpgradeContainer(d.DB, char)
	switch {
	case errors.Is(err, ErrNotEnoughMoney):
		d.back(w, r, char, "/dashboard", "Dafür reicht das Geld nicht.")
	case errors.Is(err, ErrContainerMax):
		d.back(w, r, char, "/dashboard", "Größer wird es nicht.")
	case err != nil:
		d.fail(w, r, err)
	default:
		d.back(w, r, char, "/dashboard", "Neu: "+game.ContainerLevelName(refreshed.ContainerLevel)+". Da passt mehr rein.")
	}
}

// Bafog applies for BAföG ("enabled=1") or cancels it.
func (d *Deps) Bafog(char Character, w http.ResponseWriter, r *http.Request) {
	if _, err := SetBafog(d.DB, char, r.FormValue("enabled") == "1", d.now()); err != nil {
		d.fail(w, r, err)
		return
	}
	d.back(w, r, char, "/dashboard", "")
}
