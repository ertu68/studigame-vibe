package handlers

import (
	"net/http"

	"studigame/internal/game"
	"studigame/internal/web"
)

// Health is the container's health check. It touches the database, so a broken
// volume shows up; it does not log, probes would flood the log.
func (d *Deps) Health(w http.ResponseWriter, r *http.Request) {
	if err := d.DB.PingContext(r.Context()); err != nil {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	_, _ = w.Write([]byte("OK"))
}

// Landing introduces the game; whoever is logged in goes straight on.
func (d *Deps) Landing(w http.ResponseWriter, r *http.Request) {
	if d.currentUser(r) != nil {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	data := d.baseData(w, r)
	data["Perks"] = game.SubjectPerks
	data["Invite"] = d.Config.InviteCode != ""
	web.Render(w, "landing.html", data)
}

// Help explains the rules with the numbers the game really uses.
func (d *Deps) Help(w http.ResponseWriter, r *http.Request) {
	data := d.baseData(w, r)
	data["LoggedIn"] = d.currentUser(r) != nil
	data["Perks"] = game.SubjectPerks
	data["JobRate"] = game.JobRatePerHourCents
	data["JobRaise"] = game.JobRaisePerSemester
	data["Thesis"] = game.ThesisCostCents
	data["DegreeBonus"] = game.DegreeBonusPercent
	data["Bafog"] = game.BafogPayoutCents
	data["CatchPercent"] = int(game.CrimeCatchChance * 100)
	data["DuelStake"] = game.DuelStakePercent
	data["DuelMax"] = game.DuelMaxStakeCents
	data["WGMembers"] = game.WGMaxMembers
	web.Render(w, "help.html", data)
}

func (d *Deps) Imprint(w http.ResponseWriter, r *http.Request) { d.legal(w, r, "imprint.html") }
func (d *Deps) Privacy(w http.ResponseWriter, r *http.Request) { d.legal(w, r, "privacy.html") }

func (d *Deps) legal(w http.ResponseWriter, r *http.Request, page string) {
	data := d.baseData(w, r)
	data["Operator"] = d.Config
	web.Render(w, page, data)
}

// NotFound answers everything no route matches.
func (d *Deps) NotFound(w http.ResponseWriter, r *http.Request) {
	d.errorPage(w, r, http.StatusNotFound, "Raum nicht gefunden", "Diesen Hörsaal gibt es nicht. Vielleicht war es der andere Campus.")
}
