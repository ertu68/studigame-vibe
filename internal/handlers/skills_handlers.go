package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"studigame/internal/game"
)

// SkillView is one skill as the template renders it.
type SkillView struct {
	Slug        string
	Name        string
	Description string
	Level       int
	MaxLevel    int
	CostCents   int // subject-adjusted price of the next level; 0 = max
	Duration    string
}

// Skills shows the training offers and the kiosk.
func (d *Deps) Skills(char Character, w http.ResponseWriter, r *http.Request) {
	d.render(w, r, char, "skills.html", func(data map[string]any) error {
		levels, err := SkillLevels(d.DB, char.ID)
		if err != nil {
			return err
		}
		now := d.now()
		views := make([]SkillView, 0, len(game.SkillCatalog))
		for _, s := range game.SkillCatalog {
			level := levels[s.Slug]
			views = append(views, SkillView{
				Slug: s.Slug, Name: s.Name, Description: s.Description, Level: level, MaxLevel: s.MaxLevel,
				CostCents: skillCost(char, s, level),
				Duration:  formatDuration(skillDuration(char, levels, s.Slug, now)),
			})
		}
		data["Skills"] = views
		data["CoffeeCost"] = game.CoffeeCostCents
		if CoffeeBoostActive(char, now) {
			data["CoffeeUntil"] = formatClock(*char.CaffeineUntil)
		}
		return nil
	})
}

// TrainSkill starts a level-up run for a skill.
func (d *Deps) TrainSkill(char Character, w http.ResponseWriter, r *http.Request) {
	_, err := StartSkillTraining(d.DB, char, r.FormValue("skill"), d.now())
	switch {
	case errors.Is(err, ErrSkillTrainingRunning):
		d.back(w, r, char, "/skills", "Eine Weiterbildung läuft bereits.")
	case errors.Is(err, ErrSkillUnknown):
		d.back(w, r, char, "/skills", "Diese Weiterbildung gibt es nicht.")
	case errors.Is(err, ErrSkillAtMax):
		d.back(w, r, char, "/skills", "Da gibt es nichts mehr zu lernen.")
	case errors.Is(err, ErrNotEnoughMoney):
		d.back(w, r, char, "/skills", "Dafür reicht das Geld nicht.")
	case err != nil:
		d.fail(w, r, err)
	default:
		d.back(w, r, char, "/skills", "")
	}
}

// CancelSkill aborts a running training and refunds 80 %.
func (d *Deps) CancelSkill(char Character, w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	_, err := CancelSkillTraining(d.DB, char, id)
	switch {
	case errors.Is(err, ErrNoSkillTraining):
		d.back(w, r, char, "/skills", "Diese Weiterbildung gibt es nicht mehr.")
	case err != nil:
		d.fail(w, r, err)
	default:
		d.back(w, r, char, "/skills", "Abgebrochen. 80 % der Kosten sind zurück.")
	}
}

// Coffee buys one boost from the Campus-Kiosk.
func (d *Deps) Coffee(char Character, w http.ResponseWriter, r *http.Request) {
	_, err := BuyCoffee(d.DB, char, d.now())
	switch {
	case errors.Is(err, ErrNotEnoughMoney):
		d.back(w, r, char, "/skills", "Nicht mal Geld für Kaffee.")
	case err != nil:
		d.fail(w, r, err)
	default:
		d.back(w, r, char, "/skills", "Schmeckt nach Pappe, wirkt aber.")
	}
}
