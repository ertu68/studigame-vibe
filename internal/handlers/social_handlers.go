package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"studigame/internal/game"
)

// other loads the player named in the path. On failure the response is
// already written.
func (d *Deps) other(me Character, w http.ResponseWriter, r *http.Request) (Character, bool) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64) // 0 is nobody
	c, err := OtherCharacter(d.DB, id, me.EditionID)
	switch {
	case errors.Is(err, ErrCharacterNotFound):
		d.errorPage(w, r, http.StatusNotFound, "Unbekannt verzogen", "Diese Person studiert hier nicht oder nicht mehr.")
	case err != nil:
		d.fail(w, r, err)
	default:
		return c, true
	}
	return Character{}, false
}

func playerPath(id int64) string { return "/spieler/" + strconv.FormatInt(id, 10) }

// Ranking shows the highscore, by study success, donations or WG.
func (d *Deps) Ranking(char Character, w http.ResponseWriter, r *http.Request) {
	d.render(w, r, char, "highscore.html", func(data map[string]any) (err error) {
		switch tab := r.URL.Query().Get("liste"); tab {
		case "wg":
			data["Tab"] = tab
			data["WGs"], err = TopWGs(d.DB, char.EditionID, 50)
		case "spenden":
			data["Tab"] = tab
			data["Rows"], err = Highscore(d.DB, char.EditionID, orderDonations, 50)
		default:
			data["Tab"] = "studium"
			if data["Rank"], err = StudyRank(d.DB, char); err != nil {
				return err
			}
			data["Rows"], err = Highscore(d.DB, char.EditionID, orderStudy, 50)
		}
		return err
	})
}

// duelReasons explains why a challenge is not possible.
var duelReasons = map[error]string{
	ErrDuelProtected: "Erstsemester sind außen vor. Ab dem 2. Semester geht es los.",
	ErrDuelSameWG:    "Ihr wohnt zusammen. Das klärt ihr in der Küche.",
	ErrDuelCooldown:  "Hier gab es gerade erst einen Notenvergleich. Später wieder.",
	ErrDuelTired:     "Dafür bist du zu erledigt.",
	ErrDuelBroke:     "Dafür brauchst du mindestens 10 € in der Tasche.",
}

func duelReason(err error) (string, bool) {
	for e, text := range duelReasons {
		if errors.Is(err, e) {
			return text, true
		}
	}
	return "", false
}

// Profile shows a player, the own one included.
func (d *Deps) Profile(char Character, w http.ResponseWriter, r *http.Request) {
	p, ok := d.other(char, w, r)
	if !ok {
		return
	}
	d.render(w, r, char, "player.html", func(data map[string]any) error {
		data["Player"] = p
		rank, err := StudyRank(d.DB, p)
		if err != nil {
			return err
		}
		data["Rank"] = rank
		if p.WGID != 0 {
			wg, err := WGByID(d.DB, p.WGID, p.EditionID)
			if err != nil {
				return err
			}
			data["WG"] = wg
		}
		var won, lost int
		if err := d.DB.QueryRow(
			`SELECT COALESCE(SUM((challenger_id = ?1) = won), 0), COALESCE(SUM((challenger_id = ?1) <> won), 0)
			 FROM duels WHERE challenger_id = ?1 OR defender_id = ?1`, p.ID).Scan(&won, &lost); err != nil {
			return err
		}
		data["Won"], data["Lost"] = won, lost
		// The best home the player owns, for bragging.
		var home string
		if err := d.DB.QueryRow(
			`SELECT COALESCE((SELECT s.name FROM character_items ci JOIN shop_items s ON s.id = ci.item_id
			 WHERE ci.character_id = ? AND s.category = 'housing' ORDER BY s.price_cents DESC LIMIT 1), 'Couch bei Freunden')`, p.ID).Scan(&home); err != nil {
			return err
		}
		data["Home"] = home
		if p.ID == char.ID {
			data["Self"] = true
			return nil
		}
		if data["Blocked"], err = isBlocked(d.DB, char.ID, p.ID); err != nil {
			return err
		}
		if err := duelBlocked(d.DB, char, p, d.now()); err != nil {
			text, known := duelReason(err)
			if !known {
				return err
			}
			data["NoDuel"] = text
		}
		data["DuelStake"] = game.DuelStakePercent
		data["DuelMax"] = game.DuelMaxStakeCents
		data["DuelMood"] = game.DuelMoodCost
		return nil
	})
}

// Challenge starts a Notenvergleich. Both players find the result in their log.
func (d *Deps) Challenge(char Character, w http.ResponseWriter, r *http.Request) {
	p, ok := d.other(char, w, r)
	if !ok {
		return
	}
	// The defender may have been away for days: book rest and finished shifts
	// first, so both sides compete in their current state.
	p, err := d.settle(p)
	if err != nil {
		d.fail(w, r, err)
		return
	}
	notice := ""
	if _, err := Duel(d.DB, char, p, d.roll(), d.now()); err != nil {
		text, known := duelReason(err)
		if !known && !errors.Is(err, ErrDuelSelf) {
			d.fail(w, r, err)
			return
		}
		notice = text
	}
	d.back(w, r, char, playerPath(p.ID), notice)
}

// Block stops or allows messages from a player.
func (d *Deps) Block(char Character, w http.ResponseWriter, r *http.Request) {
	p, ok := d.other(char, w, r)
	if !ok {
		return
	}
	if err := SetBlocked(d.DB, char.ID, p.ID, r.FormValue("blocked") == "1"); err != nil {
		d.fail(w, r, err)
		return
	}
	d.back(w, r, char, playerPath(p.ID), "")
}

// ReportPlayer files a complaint and mails it to the operator.
func (d *Deps) ReportPlayer(char Character, w http.ResponseWriter, r *http.Request) {
	p, ok := d.other(char, w, r)
	if !ok {
		return
	}
	messageID, _ := strconv.ParseInt(r.FormValue("message"), 10, 64) // 0 means the profile itself
	body, err := Report(d.DB, char, p, messageID, d.now())
	if errors.Is(err, ErrCharacterNotFound) {
		d.back(w, r, char, playerPath(p.ID), "Diese Nachricht gibt es nicht mehr.")
		return
	}
	if err != nil {
		d.fail(w, r, err)
		return
	}
	if d.Config.OperatorEmail != "" {
		d.inBackground("report mail", func() error {
			return d.Mailer.Send(d.Config.OperatorEmail, "Studigame: Meldung",
				fmt.Sprintf("%s meldet %s:\n\n%s\n", char.Name, p.Name, body))
		})
	}
	d.back(w, r, char, playerPath(p.ID), "Danke, die Meldung ist angekommen und wird angesehen.")
}

// Mailbox lists all conversations.
func (d *Deps) Mailbox(char Character, w http.ResponseWriter, r *http.Request) {
	d.render(w, r, char, "mailbox.html", func(data map[string]any) (err error) {
		data["Conversations"], err = Inbox(d.DB, char.ID)
		return err
	})
}

// Conversation shows the messages with one player.
func (d *Deps) Conversation(char Character, w http.ResponseWriter, r *http.Request) {
	p, ok := d.other(char, w, r)
	if !ok {
		return
	}
	// Loaded first: it marks the messages as read, and the badge should know.
	messages, err := Thread(d.DB, char.ID, p.ID)
	if err != nil {
		d.fail(w, r, err)
		return
	}
	d.render(w, r, char, "conversation.html", func(data map[string]any) error {
		data["Player"] = p
		data["Messages"] = messages
		data["MaxLength"] = maxMessageRunes
		return nil
	})
}

// Write sends a private message.
func (d *Deps) Write(char Character, w http.ResponseWriter, r *http.Request) {
	p, ok := d.other(char, w, r)
	if !ok {
		return
	}
	path := "/post/" + strconv.FormatInt(p.ID, 10)
	err := SendMessage(d.DB, char, p, r.FormValue("body"), d.now())
	switch {
	case errors.Is(err, ErrMessageInvalid):
		d.back(w, r, char, path, messageRules)
	case errors.Is(err, ErrBlocked), errors.Is(err, ErrCharacterNotFound):
		d.back(w, r, char, path, "Diese Person nimmt von dir keine Post an.")
	case err != nil:
		d.fail(w, r, err)
	default:
		d.back(w, r, char, path, "")
	}
}

var messageRules = fmt.Sprintf("Eine Nachricht braucht 1 bis %d Zeichen.", maxMessageRunes)
