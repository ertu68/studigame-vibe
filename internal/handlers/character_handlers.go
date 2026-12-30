package handlers

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"studigame/internal/game"
	"studigame/internal/web"
)

const nameRules = "3 bis 20 Zeichen: Buchstaben, Ziffern, Leerzeichen, Punkt, Binde- und Unterstrich."

// namePattern keeps names readable: no control characters, no invisible tricks,
// a letter or digit at both ends.
var namePattern = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} ._-]{1,18}[\p{L}\p{N}]$`)

// validName is used for characters and WGs alike.
func validName(name string) bool { return namePattern.MatchString(name) }

// CharacterNewForm shows the Studienfach picker and name field for onboarding.
func (d *Deps) CharacterNewForm(u *user, w http.ResponseWriter, r *http.Request) {
	if _, err := AnyCharacterForUser(d.DB, u.ID); err == nil {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	name := u.Name
	if !validName(name) {
		name = ""
	}
	d.renderCharacterForm(w, r, name, "")
}

// CharacterNew creates the character and drops the player on the dashboard.
func (d *Deps) CharacterNew(u *user, w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	subjectID, err := strconv.ParseInt(r.FormValue("subject"), 10, 64)

	if !validName(name) {
		d.renderCharacterForm(w, r, name, nameRules)
		return
	}
	if err != nil {
		d.renderCharacterForm(w, r, name, "Bitte wähle ein Studienfach.")
		return
	}

	edition, err := activeEditionSlug(d.DB)
	if err != nil {
		d.renderCharacterForm(w, r, name, "Gerade ist keine Stadt offen.")
		return
	}

	char, err := CreateCharacter(d.DB, u.ID, edition, subjectID, name)
	switch {
	case errors.Is(err, ErrNameTaken):
		d.renderCharacterForm(w, r, name, "Diesen Namen gibt es in der Stadt schon.")
		return
	case errors.Is(err, ErrCharacterExists):
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	case errors.Is(err, ErrEditionNotFound):
		d.renderCharacterForm(w, r, name, "Diese Stadt ist gerade nicht offen.")
		return
	case errors.Is(err, ErrSubjectNotFound):
		d.renderCharacterForm(w, r, name, "Dieses Studienfach gibt es hier nicht.")
		return
	case err != nil:
		d.fail(w, r, err)
		return
	}

	slog.Info("Character created", "characterID", char.ID, "userID", u.ID, "subject", subjectID)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

// activeEditionSlug returns the slug of the single open edition (MVP).
func activeEditionSlug(db *sql.DB) (string, error) {
	editions, err := ActiveEditions(db)
	if err != nil {
		return "", err
	}
	if len(editions) != 1 {
		return "", ErrEditionNotFound
	}
	return editions[0].Slug, nil
}

func (d *Deps) renderCharacterForm(w http.ResponseWriter, r *http.Request, name, msg string) {
	editions, err := ActiveEditions(d.DB)
	if err == nil && len(editions) == 0 {
		err = ErrEditionNotFound
	}
	if err != nil {
		d.fail(w, r, err)
		return
	}
	edition := editions[0]
	subjects, err := ActiveSubjects(d.DB, edition.ID)
	if err != nil {
		d.fail(w, r, err)
		return
	}
	data := d.baseData(w, r)
	data["Edition"] = edition
	data["Subjects"] = subjects
	data["Perks"] = game.SubjectPerks
	data["NameRules"] = nameRules
	data["Name"] = name
	data["Error"] = msg
	web.Render(w, "character_new.html", data)
}
