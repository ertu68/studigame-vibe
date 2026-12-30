package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"studigame/internal/game"
)

// WGUpgradeView is one row of the shared equipment.
type WGUpgradeView struct {
	game.WGUpgrade
	Level     int
	CostCents int // 0 = max
}

// WGPage shows the own WG, or the flats on offer.
func (d *Deps) WGPage(char Character, w http.ResponseWriter, r *http.Request) {
	d.render(w, r, char, "wg.html", func(data map[string]any) (err error) {
		data["MaxMembers"] = game.WGMaxMembers
		data["MaxLevel"] = game.WGMaxLevel
		if char.WGID == 0 {
			data["FoundCost"] = game.WGFoundCostCents
			data["NameRules"] = nameRules
			data["Offers"], err = OpenWGs(d.DB, char.EditionID, 50)
			return err
		}
		wg, err := WGByID(d.DB, char.WGID, char.EditionID)
		if err != nil {
			return err
		}
		upgrades := make([]WGUpgradeView, 0, len(game.WGUpgrades))
		for _, u := range game.WGUpgrades {
			level := wg.Levels[u.Slug]
			upgrades = append(upgrades, WGUpgradeView{u, level, game.WGUpgradeCostCents(level)})
		}
		data["WG"] = wg
		data["Upgrades"] = upgrades
		data["Founder"] = wg.FounderID == char.ID
		data["MaxLength"] = maxMessageRunes
		if data["Members"], err = WGMembers(d.DB, wg.ID, char.EditionID); err != nil {
			return err
		}
		data["Board"], err = WGBoard(d.DB, char.ID, wg.ID)
		return err
	})
}

// wgDone answers every WG click: known problems become a notice.
func (d *Deps) wgDone(char Character, w http.ResponseWriter, r *http.Request, err error, success string) {
	for known, text := range map[error]string{
		ErrWGNameTaken:    "Eine WG mit diesem Namen gibt es schon.",
		ErrWGFull:         "Da ist gerade nichts frei.",
		ErrInWG:           "Du wohnst schon in einer WG.",
		ErrNotFounder:     "Das darf nur, wer den Hauptmietvertrag hat.",
		ErrWGNotFound:     "Diese WG gibt es nicht.",
		ErrBadAmount:      "Bitte einen Betrag in ganzen Euro angeben.",
		ErrWGMaxLevel:     "Besser wird es nicht.",
		ErrNotEnoughMoney: "Dafür reicht das Geld nicht.",
		ErrMessageInvalid: messageRules,
	} {
		if errors.Is(err, known) {
			d.back(w, r, char, "/wg", text)
			return
		}
	}
	if err != nil {
		d.fail(w, r, err)
		return
	}
	d.back(w, r, char, "/wg", success)
}

// WGFound opens a new WG.
func (d *Deps) WGFound(char Character, w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	if !validName(name) {
		d.back(w, r, char, "/wg", nameRules)
		return
	}
	d.wgDone(char, w, r, FoundWG(d.DB, char, name, d.now()), "Schlüssel übergeben. Der Hauptmietvertrag läuft auf dich.")
}

// WGJoin moves into an open WG.
func (d *Deps) WGJoin(char Character, w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.FormValue("wg"), 10, 64)
	d.wgDone(char, w, r, JoinWG(d.DB, char, id, d.now()), "Eingezogen. Der Putzplan hängt am Kühlschrank.")
}

// WGLeave moves out.
func (d *Deps) WGLeave(char Character, w http.ResponseWriter, r *http.Request) {
	d.wgDone(char, w, r, LeaveWG(d.DB, char), "Ausgezogen. Die Kaution siehst du nie wieder.")
}

// WGKick throws a member out.
func (d *Deps) WGKick(char Character, w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.FormValue("member"), 10, 64)
	d.wgDone(char, w, r, KickFromWG(d.DB, char, id, d.now()), "Zimmer gekündigt.")
}

// WGDoor opens or closes the WG for new members.
func (d *Deps) WGDoor(char Character, w http.ResponseWriter, r *http.Request) {
	d.wgDone(char, w, r, SetWGOpen(d.DB, char, r.FormValue("open") == "1"), "")
}

// WGDeposit pays whole euros into the shared cash box.
func (d *Deps) WGDeposit(char Character, w http.ResponseWriter, r *http.Request) {
	euros, err := strconv.Atoi(strings.TrimSpace(r.FormValue("euros")))
	if err != nil || euros <= 0 || euros > 100000 {
		d.wgDone(char, w, r, ErrBadAmount, "")
		return
	}
	d.wgDone(char, w, r, DepositWG(d.DB, char, euros*100), "Liegt in der Kasse. Die anderen haben es gesehen.")
}

// WGUpgrade buys shared equipment.
func (d *Deps) WGUpgrade(char Character, w http.ResponseWriter, r *http.Request) {
	d.wgDone(char, w, r, BuyWGUpgrade(d.DB, char, r.FormValue("upgrade"), d.now()), "")
}

// WGPost writes on the board.
func (d *Deps) WGPost(char Character, w http.ResponseWriter, r *http.Request) {
	d.wgDone(char, w, r, PostToWG(d.DB, char, r.FormValue("body"), d.now()), "")
}
