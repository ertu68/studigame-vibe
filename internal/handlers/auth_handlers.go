package handlers

import (
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"studigame/internal/auth"
	"studigame/internal/web"
)

func (d *Deps) RegisterForm(w http.ResponseWriter, r *http.Request) {
	data := d.baseData(w, r)
	data["Cities"] = auth.UniCities
	data["NeedsInvite"] = d.Config.InviteCode != ""
	web.Render(w, "register.html", data)
}

// VerifyForm shows a button instead of spending the token right away: link
// scanners in mail programs open every link once.
func (d *Deps) VerifyForm(w http.ResponseWriter, r *http.Request) {
	data := d.baseData(w, r)
	data["Token"] = r.URL.Query().Get("token")
	web.Render(w, "verify_confirm.html", data)
}

func (d *Deps) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	data := d.baseData(w, r)
	if err := auth.VerifyEmail(d.DB, r.FormValue("token")); err != nil {
		if !errors.Is(err, auth.ErrInvalidVerifyLink) {
			d.fail(w, r, err)
			return
		}
		data["Error"] = "Der Link ist ungültig oder abgelaufen."
	} else {
		data["Done"] = true
	}
	web.Render(w, "verify_confirm.html", data)
}

func (d *Deps) Register(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")
	city := r.FormValue("city")

	if d.Config.InviteCode != "" &&
		subtle.ConstantTimeCompare([]byte(strings.TrimSpace(r.FormValue("invite"))), []byte(d.Config.InviteCode)) != 1 {
		d.renderRegisterError(w, r, name, email, city, "Der Einladungscode stimmt nicht.")
		return
	}
	if name == "" || utf8.RuneCountInString(name) > 40 || !slices.Contains(auth.UniCities, city) {
		d.renderRegisterError(w, r, name, email, city, "Bitte alle Felder ausfüllen.")
		return
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 254 {
		d.renderRegisterError(w, r, name, email, city, "Diese E-Mail-Adresse ist ungültig.")
		return
	}
	if msg := auth.PasswordProblem(password); msg != "" {
		d.renderRegisterError(w, r, name, email, city, msg)
		return
	}

	userID, err := auth.Register(d.DB, name, email, password, city)
	if err != nil {
		if errors.Is(err, auth.ErrEmailTaken) {
			slog.Info("Registration attempt with existing email")
			d.renderRegisterError(w, r, name, email, city, "Diese E-Mail ist bereits registriert.")
			return
		}
		d.fail(w, r, err)
		return
	}

	data := d.baseData(w, r)
	data["Email"] = email
	if err := auth.RequestEmailVerification(d.DB, d.Mailer, d.Config.BaseURL(), userID, email, time.Hour); err != nil {
		// The account exists, so the page with the resend button is the way out.
		slog.Error("Failed to send verification email", "error", err, "userID", userID)
		data["Error"] = "Die Mail ging nicht raus. Warte eine Minute und fordere sie neu an."
	} else {
		slog.Info("User registered", "userID", userID)
	}
	web.Render(w, "register_verify.html", data)
}

// inBackground runs a job that talks to the mail server. The answer to the
// visitor must not depend on it: a slower response would reveal that an
// account exists.
func (d *Deps) inBackground(what string, job func() error) {
	go func() {
		if err := job(); err != nil {
			slog.Error("Background job failed", "job", what, "error", err)
		}
	}()
}

// ResendVerification mails a fresh confirmation link. The answer is the same
// whether or not the address belongs to an unverified account.
func (d *Deps) ResendVerification(w http.ResponseWriter, r *http.Request) {
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	d.inBackground("resend verification", func() error {
		return auth.ResendVerification(d.DB, d.Mailer, d.Config.BaseURL(), email, time.Hour)
	})
	data := d.baseData(w, r)
	data["Email"] = email
	web.Render(w, "register_verify.html", data)
}

func (d *Deps) renderRegisterError(w http.ResponseWriter, r *http.Request, name, email, city, msg string) {
	data := d.baseData(w, r)
	data["Name"] = name
	data["Email"] = email
	data["City"] = city
	data["Cities"] = auth.UniCities
	data["NeedsInvite"] = d.Config.InviteCode != ""
	data["Error"] = msg
	web.Render(w, "register.html", data)
}

func (d *Deps) LoginForm(w http.ResponseWriter, r *http.Request) {
	web.Render(w, "login.html", d.baseData(w, r))
}

func (d *Deps) Login(w http.ResponseWriter, r *http.Request) {
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	userID, err := auth.Authenticate(d.DB, email, password)
	if err != nil {
		if errors.Is(err, auth.ErrUnverifiedEmail) {
			slog.Info("Unverified user login attempt")
			data := d.baseData(w, r)
			data["Email"] = email
			data["Unverified"] = true
			data["Error"] = "Bitte bestätige zuerst deine E-Mail."
			web.Render(w, "login.html", data)
			return
		}
		if errors.Is(err, auth.ErrInvalidLogin) || errors.Is(err, auth.ErrBanned) {
			slog.Info("Failed login attempt")
		} else {
			slog.Error("Authentication failed with unexpected error", "error", err)
		}
		data := d.baseData(w, r)
		data["Email"] = email
		data["Error"] = "E-Mail oder Passwort falsch."
		if errors.Is(err, auth.ErrBanned) {
			data["Error"] = "Dieses Konto ist gesperrt. Fragen dazu an die Adresse im Impressum."
		}
		web.Render(w, "login.html", data)
		return
	}
	rawToken, err := d.Sessions.Create(userID)
	if err != nil {
		d.fail(w, r, err)
		return
	}
	auth.SetSessionCookie(w, rawToken, d.Config.Production)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (d *Deps) Logout(w http.ResponseWriter, r *http.Request) {
	if rawToken := auth.ReadSessionCookie(r); rawToken != "" {
		err := d.Sessions.Delete(rawToken)
		if err != nil {
			slog.Warn("Failed to delete session", "error", err)
		}
	}
	auth.ClearSessionCookie(w, d.Config.Production)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (d *Deps) ResetPasswordRequestForm(w http.ResponseWriter, r *http.Request) {
	web.Render(w, "reset_request.html", d.baseData(w, r))
}

func (d *Deps) ResetPasswordRequest(w http.ResponseWriter, r *http.Request) {
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	ttl := time.Duration(d.Config.ResetTokenTTLMin) * time.Minute
	d.inBackground("password reset", func() error {
		return auth.RequestPasswordReset(d.DB, d.Mailer, d.Config.BaseURL(), email, ttl)
	})
	data := d.baseData(w, r)
	data["Sent"] = true
	web.Render(w, "reset_request.html", data)
}

func (d *Deps) ResetPasswordConfirmForm(w http.ResponseWriter, r *http.Request) {
	data := d.baseData(w, r)
	data["Token"] = r.URL.Query().Get("token")
	web.Render(w, "reset_confirm.html", data)
}

func (d *Deps) ResetPasswordConfirm(w http.ResponseWriter, r *http.Request) {
	token := r.FormValue("token")
	password := r.FormValue("password")

	if msg := auth.PasswordProblem(password); msg != "" {
		slog.Warn("Password reset attempt with unusable password")
		data := d.baseData(w, r)
		data["Token"] = token
		data["Error"] = msg
		web.Render(w, "reset_confirm.html", data)
		return
	}

	if err := auth.ResetPassword(d.DB, token, password); err != nil {
		if errors.Is(err, auth.ErrInvalidResetLink) {
			slog.Info("Password reset attempt with invalid token")
		} else {
			slog.Error("Password reset failed with unexpected error", "error", err)
		}
		data := d.baseData(w, r)
		data["Token"] = token
		data["Error"] = "Der Link ist ungültig oder abgelaufen."
		web.Render(w, "reset_confirm.html", data)
		return
	}

	slog.Info("Password reset successful")
	data := d.baseData(w, r)
	data["Done"] = true
	web.Render(w, "reset_confirm.html", data)
}
