package handlers

import (
	"net/http"
	"time"

	"studigame/internal/httpx"
)

// Routes is the one routing table, used by main and by the tests. A new POST
// goes through post or authPost and gets CSRF check and rate limit for free.
func (d *Deps) Routes() http.Handler {
	mux := http.NewServeMux()
	authLimiter := httpx.NewIPRateLimiter(10, time.Minute)
	gameLimiter := httpx.NewIPRateLimiter(60, time.Minute)
	messageLimiter := httpx.NewIPRateLimiter(10, time.Minute)

	get := func(path string, h http.HandlerFunc) { mux.HandleFunc("GET "+path, h) }
	postWith := func(l *httpx.IPRateLimiter) func(string, http.HandlerFunc) {
		return func(path string, h http.HandlerFunc) {
			mux.HandleFunc("POST "+path, l.Middleware(RequireCSRF(h)))
		}
	}
	authPost, post, messagePost := postWith(authLimiter), postWith(gameLimiter), postWith(messageLimiter)

	static := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	mux.Handle("GET /static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		static.ServeHTTP(w, r)
	}))
	get("/healthz", d.Health)

	// Public pages
	get("/{$}", d.Landing)
	get("/hilfe", d.Help)
	get("/impressum", d.Imprint)
	get("/datenschutz", d.Privacy)
	mux.HandleFunc("/", d.NotFound)

	// Account
	get("/register", d.RegisterForm)
	authPost("/register", d.Register)
	get("/verify", d.VerifyForm)
	authPost("/verify", d.VerifyEmail)
	authPost("/verify/resend", d.ResendVerification)
	get("/login", d.LoginForm)
	authPost("/login", d.Login)
	post("/logout", d.Logout)
	get("/reset-password", d.ResetPasswordRequestForm)
	authPost("/reset-password", d.ResetPasswordRequest)
	get("/reset-password/confirm", d.ResetPasswordConfirmForm)
	authPost("/reset-password/confirm", d.ResetPasswordConfirm)
	get("/konto", d.RequireAuth(d.Account))
	authPost("/konto/passwort", d.RequireAuth(d.ChangePassword))
	authPost("/konto/loeschen", d.RequireAuth(d.DeleteAccount))
	get("/character/new", d.RequireAuth(d.CharacterNewForm))
	post("/character/new", d.RequireAuth(d.CharacterNew))

	// Game
	get("/dashboard", d.play(d.Dashboard))
	get("/kasse", d.play(d.Statement))
	post("/actions/upgrade-container", d.play(d.ContainerUpgrade))
	post("/bafog/toggle", d.play(d.Bafog))
	get("/actions", d.play(d.Work))
	post("/actions/start", d.play(d.StartShift))
	post("/actions/abort", d.play(d.AbortShift))
	get("/klausur", d.play(d.Study))
	post("/klausur/abschluss", d.play(d.Graduate))
	get("/skills", d.play(d.Skills))
	post("/skills/train", d.play(d.TrainSkill))
	post("/skills/cancel", d.play(d.CancelSkill))
	post("/kiosk/coffee", d.play(d.Coffee))
	get("/shop", d.play(d.Shop))
	post("/shop/purchase", d.play(d.Purchase))

	// Other players
	get("/highscore", d.play(d.Ranking))
	get("/spieler/{id}", d.play(d.Profile))
	post("/spieler/{id}/duell", d.play(d.Challenge))
	post("/spieler/{id}/blockieren", d.play(d.Block))
	messagePost("/spieler/{id}/melden", d.play(d.ReportPlayer))
	get("/post", d.play(d.Mailbox))
	get("/post/{id}", d.play(d.Conversation))
	messagePost("/post/{id}", d.play(d.Write))
	get("/wg", d.play(d.WGPage))
	post("/wg/gruenden", d.play(d.WGFound))
	post("/wg/einziehen", d.play(d.WGJoin))
	post("/wg/ausziehen", d.play(d.WGLeave))
	post("/wg/rauswerfen", d.play(d.WGKick))
	post("/wg/tuer", d.play(d.WGDoor))
	post("/wg/kasse", d.play(d.WGDeposit))
	post("/wg/ausbauen", d.play(d.WGUpgrade))
	messagePost("/wg/brett", d.play(d.WGPost))
	return mux
}
