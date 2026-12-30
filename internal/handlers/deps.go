// Package handlers wires HTTP requests to the auth/db logic and renders templates.
package handlers

import (
	"database/sql"
	"errors"
	"log/slog"
	"math/rand"
	"net/http"
	"time"

	"studigame/internal/auth"
	"studigame/internal/config"
	"studigame/internal/game"
	"studigame/internal/web"
)

type Deps struct {
	DB       *sql.DB
	Sessions *auth.SessionStore
	Mailer   auth.Mailer
	Config   config.Config

	// Now and Roll are injected so tests can pin time and luck.
	Now  func() time.Time
	Roll func() float64
}

func (d *Deps) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now().UTC() // DB times are always UTC, whatever TZ the server has
}

func (d *Deps) roll() float64 {
	if d.Roll != nil {
		return d.Roll()
	}
	// #nosec G404 -- Gameplay odds are not security-sensitive; tests inject deterministic rolls.
	return rand.Float64()
}

type user struct {
	ID   int64
	Name string
	City string
}

// currentUser loads the logged-in user for a request, or nil if anonymous.
func (d *Deps) currentUser(r *http.Request) *user {
	rawToken := auth.ReadSessionCookie(r)
	sess, err := d.Sessions.Get(rawToken)
	if err != nil {
		if err != auth.ErrSessionNotFound {
			slog.Warn("Session retrieval error", "error", err)
		}
		return nil
	}
	var u user
	err = d.DB.QueryRow(`SELECT id, name, city FROM users WHERE id = ? AND banned = FALSE`, sess.UserID).Scan(&u.ID, &u.Name, &u.City)
	if err != nil {
		if err != sql.ErrNoRows {
			slog.Error("Failed to get user", "error", err, "userID", sess.UserID)
		}
		return nil
	}
	return &u
}

// baseData seeds template data every page needs.
func (d *Deps) baseData(w http.ResponseWriter, r *http.Request) map[string]any {
	return map[string]any{
		"SiteName":   d.Config.SiteName,
		"CSRFToken":  auth.EnsureCSRFToken(w, r, d.Config.Production),
		"ActivePath": r.URL.Path,
	}
}

// gameData adds what the frame around every game page shows: the status box,
// a running activity, unread mail and notices that were not shown yet.
func (d *Deps) gameData(w http.ResponseWriter, r *http.Request, char Character) (map[string]any, error) {
	data := d.baseData(w, r)
	capacity, err := capacityOf(d.DB, char)
	if err != nil {
		return nil, err
	}
	unread, err := UnreadMessages(d.DB, char.ID)
	if err != nil {
		return nil, err
	}
	data["Me"] = char
	data["Capacity"] = capacity
	data["Room"] = max(0, capacity-char.MoneyCents)
	data["ContainerName"] = game.ContainerLevelName(char.ContainerLevel)
	data["Unread"] = unread

	open, err := FindOpenAction(d.DB, char.ID)
	switch {
	case err == nil:
		data["Open"] = open
		data["BusyWith"] = actionInProgressLabel(open.Kind)
		d.addCountdown(data, "Busy", open.EndsAt)
	case !errors.Is(err, ErrNoOpenAction):
		return nil, err
	}
	training, err := FindSkillTraining(d.DB, char.ID)
	switch {
	case err == nil:
		data["Training"] = training
		if s := game.SkillBySlug(training.Skill); s != nil {
			data["TrainingName"] = s.Name
		}
		d.addCountdown(data, "Training", training.EndsAt)
	case !errors.Is(err, ErrNoSkillTraining):
		return nil, err
	}

	notices, err := takeUnseen(d.DB, char.ID)
	if err != nil {
		return nil, err
	}
	data["Notices"] = notices
	return data, nil
}

// addCountdown provides both the live and the no-JS form of a remaining time.
func (d *Deps) addCountdown(data map[string]any, prefix string, endsAt time.Time) {
	remaining := max(0, endsAt.Sub(d.now()))
	data[prefix+"Left"] = formatDuration(remaining)
	data[prefix+"Back"] = formatClock(endsAt)
	// Seconds, not a timestamp: the visitor's clock may be wrong. One second of
	// slack so the reload never arrives before the shift is due.
	data[prefix+"Refresh"] = int(remaining.Seconds()) + 1
}

// render draws a game page. fill adds the page's own data and may be nil.
func (d *Deps) render(w http.ResponseWriter, r *http.Request, char Character, page string, fill func(map[string]any) error) {
	data, err := d.gameData(w, r, char)
	if err == nil && fill != nil {
		err = fill(data)
	}
	if err != nil {
		d.fail(w, r, err)
		return
	}
	web.Render(w, page, data)
}

// fail logs an unexpected error and shows the error page.
func (d *Deps) fail(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("Request failed", "error", err, "method", r.Method, "path", r.URL.Path)
	d.errorPage(w, r, http.StatusInternalServerError, "Da ist etwas umgefallen", "Der Fehler ist notiert. Versuch es gleich noch einmal.")
}

func (d *Deps) errorPage(w http.ResponseWriter, r *http.Request, status int, title, text string) {
	data := d.baseData(w, r)
	data["Title"] = title
	data["Text"] = text
	web.RenderStatus(w, status, "error.html", data)
}

// back answers a click: a redirect to a fixed page, with an optional one-off
// notice for the player.
func (d *Deps) back(w http.ResponseWriter, r *http.Request, char Character, path, notice string) {
	if notice != "" {
		if err := addEvent(d.DB, char.ID, "", notice, d.now()); err != nil {
			d.fail(w, r, err)
			return
		}
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

// RequireAuth redirects anonymous visitors to /login before running the handler.
func (d *Deps) RequireAuth(next func(*user, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := d.currentUser(r)
		if u == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(u, w, r)
	}
}

// play loads the character and settles everything that is due before the
// handler runs, so every page and every click works on the current state.
func (d *Deps) play(next func(Character, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return d.RequireAuth(func(u *user, w http.ResponseWriter, r *http.Request) {
		char, err := AnyCharacterForUser(d.DB, u.ID)
		if errors.Is(err, ErrCharacterNotFound) {
			http.Redirect(w, r, "/character/new", http.StatusSeeOther)
			return
		}
		if err == nil {
			char, err = d.settle(char)
		}
		if err != nil {
			d.fail(w, r, err)
			return
		}
		next(char, w, r)
	})
}

// settle books BAföG, a finished shift, finished training, rest and passive
// income, and returns the refreshed character. Each step is its own
// transaction and safe to repeat.
func (d *Deps) settle(char Character) (Character, error) {
	now := d.now()
	if _, err := CollectBafog(d.DB, char, now); err != nil {
		return char, err
	}
	if _, err := ResolveDueAction(d.DB, char, now, d.roll()); err != nil {
		return char, err
	}
	if err := ResolveSkillTrainings(d.DB, char.ID, now); err != nil {
		return char, err
	}
	if err := SettleRest(d.DB, char, now); err != nil {
		return char, err
	}
	return CharacterForUser(d.DB, char.UserID, char.EditionID)
}

// RequireCSRF rejects POSTs whose csrf_token field doesn't match the cookie.
func RequireCSRF(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !auth.ValidCSRFRequest(r) {
			slog.Warn("CSRF validation failed", "method", r.Method, "path", r.URL.Path)
			http.Error(w, "Das Formular ist abgelaufen. Lade die Seite neu und versuch es noch einmal.", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}
