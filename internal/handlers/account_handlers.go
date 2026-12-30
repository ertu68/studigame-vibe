package handlers

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"studigame/internal/auth"
	"studigame/internal/web"
)

// Account shows password change and account deletion. It works without a
// character, so it does not use the game frame.
func (d *Deps) Account(_ *user, w http.ResponseWriter, r *http.Request) {
	d.renderAccount(w, r, "")
}

func (d *Deps) renderAccount(w http.ResponseWriter, r *http.Request, msg string) {
	data := d.baseData(w, r)
	data["Error"] = msg
	web.Render(w, "account.html", data)
}

// passwordOK checks the current password and answers the request if it is wrong.
func (d *Deps) passwordOK(u *user, w http.ResponseWriter, r *http.Request) bool {
	err := auth.CheckPassword(d.DB, u.ID, r.FormValue("current"))
	switch {
	case errors.Is(err, auth.ErrInvalidLogin):
		d.renderAccount(w, r, "Das aktuelle Passwort stimmt nicht.")
	case err != nil:
		d.fail(w, r, err)
	default:
		return true
	}
	return false
}

// ChangePassword sets a new password and ends all sessions.
func (d *Deps) ChangePassword(u *user, w http.ResponseWriter, r *http.Request) {
	if !d.passwordOK(u, w, r) {
		return
	}
	password := r.FormValue("password")
	if msg := auth.PasswordProblem(password); msg != "" {
		d.renderAccount(w, r, msg)
		return
	}
	if err := auth.ChangePassword(d.DB, u.ID, password); err != nil {
		d.fail(w, r, err)
		return
	}
	auth.ClearSessionCookie(w, d.Config.Production)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// DeleteAccount removes the user and everything attached to it.
func (d *Deps) DeleteAccount(u *user, w http.ResponseWriter, r *http.Request) {
	if !d.passwordOK(u, w, r) {
		return
	}
	if err := DeleteUser(d.DB, u.ID); err != nil {
		d.fail(w, r, err)
		return
	}
	slog.Info("Account deleted", "userID", u.ID)
	auth.ClearSessionCookie(w, d.Config.Production)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// SetBanned locks a player out or lets them back in. A ban also ends the
// tenancy, so no WG is left with a main tenant who cannot log in.
func SetBanned(db *sql.DB, name string, banned bool) (retErr error) {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer rollback(tx, &retErr)
	var userID, characterID int64
	err = tx.QueryRow(`SELECT user_id, id FROM characters WHERE name = ? COLLATE NOCASE`, name).Scan(&userID, &characterID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCharacterNotFound
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE users SET banned = ? WHERE id = ?`, banned, userID); err != nil {
		return err
	}
	if banned {
		if err := leaveWG(tx, characterID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteUser deletes an account. The foreign keys take characters, messages and
// bookings along; the WG needs a new main tenant first.
func DeleteUser(db *sql.DB, userID int64) (retErr error) {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer rollback(tx, &retErr)
	var characterID int64
	err = tx.QueryRow(`SELECT id FROM characters WHERE user_id = ?`, userID).Scan(&characterID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil {
		if err := leaveWG(tx, characterID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM users WHERE id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}
