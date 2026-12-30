package handlers

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"studigame/internal/auth"
	"studigame/internal/config"
)

// gameLoopServer wires the routes of the game loop against a temp database and
// a fixed clock, so a test can walk the same path a browser would.
type gameLoopServer struct {
	t      *testing.T
	deps   *Deps
	server *httptest.Server
	client *http.Client
	now    time.Time
}

func newGameLoopServer(t *testing.T) *gameLoopServer {
	t.Helper()
	conn := testDB(t)

	gs := &gameLoopServer{
		t:   t,
		now: time.Date(2026, 8, 26, 8, 0, 0, 0, time.UTC),
	}
	gs.deps = &Deps{
		DB:       conn,
		Sessions: auth.NewSessionStore(conn),
		Mailer:   auth.ConsoleMailer{},
		Config:   config.Config{SiteName: "Testspiel", SiteDomain: "example.test"},
		Now:      func() time.Time { return gs.now },
		Roll:     func() float64 { return 0.5 },
	}

	gs.server = httptest.NewServer(gs.deps.Routes())
	t.Cleanup(gs.server.Close)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	gs.client = &http.Client{Jar: jar}
	return gs
}

func (gs *gameLoopServer) get(path string) (*http.Response, string) {
	gs.t.Helper()
	resp, err := gs.client.Get(gs.server.URL + path)
	if err != nil {
		gs.t.Fatalf("GET %s: %v", path, err)
	}
	return resp, readBody(gs.t, resp)
}

func (gs *gameLoopServer) post(path string, form url.Values) (*http.Response, string) {
	gs.t.Helper()
	form.Set("csrf_token", gs.csrfToken())
	resp, err := gs.client.PostForm(gs.server.URL+path, form)
	if err != nil {
		gs.t.Fatalf("POST %s: %v", path, err)
	}
	return resp, readBody(gs.t, resp)
}

// csrfToken reads the double-submit cookie the server handed out.
func (gs *gameLoopServer) csrfToken() string {
	gs.t.Helper()
	u, _ := url.Parse(gs.server.URL)
	for _, c := range gs.client.Jar.Cookies(u) {
		if c.Name == "csrf_token" {
			return c.Value
		}
	}
	gs.t.Fatal("no csrf cookie issued")
	return ""
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	return string(body)
}

// registerVerified creates a user that can log in straight away.
func (gs *gameLoopServer) registerVerified(name, email string) {
	gs.t.Helper()
	if _, err := auth.Register(gs.deps.DB, name, email, "hunter22", "Köln"); err != nil {
		gs.t.Fatalf("register: %v", err)
	}
	if _, err := gs.deps.DB.Exec(`UPDATE users SET verified = TRUE WHERE email = ?`, email); err != nil {
		gs.t.Fatalf("verify user: %v", err)
	}
}

// subjectID resolves a Studienfach name to its id for the form.
func (gs *gameLoopServer) subjectID(name string) string {
	gs.t.Helper()
	var id int64
	err := gs.deps.DB.QueryRow(
		`SELECT s.id FROM subjects s JOIN editions e ON e.id = s.edition_id
		 WHERE e.slug = 'studistadt' AND s.name = ?`, name).Scan(&id)
	if err != nil {
		gs.t.Fatalf("resolve subject %q: %v", name, err)
	}
	return strconv.FormatInt(id, 10)
}

// TestGameLoop walks login, character creation, a collect shift and its payout.
func TestGameLoop(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.registerVerified("Tessa", "tessa@example.com")

	// The form issues the CSRF cookie the POST needs.
	gs.get("/login")
	resp, _ := gs.post("/login", url.Values{
		"email":    {"tessa@example.com"},
		"password": {"hunter22"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login: status %d", resp.StatusCode)
	}

	// Without a character the dashboard sends the player to onboarding.
	resp, body := gs.get("/dashboard")
	if !strings.Contains(body, "Neu anfangen") {
		t.Fatalf("expected onboarding, got status %d body %q", resp.StatusCode, truncate(body))
	}

	resp, body = gs.post("/character/new", url.Values{
		"subject": {gs.subjectID("Informatik")},
		"name":    {"Tessa"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create character: status %d", resp.StatusCode)
	}
	if !strings.Contains(body, "Informatik") {
		t.Fatalf("dashboard missing subject: %q", truncate(body))
	}
	if !strings.Contains(body, "10,00 €") {
		t.Fatalf("dashboard missing start capital: %q", truncate(body))
	}

	// Start a one hour shift.
	resp, body = gs.post("/actions/start", url.Values{"kind": {"collect"}, "duration": {"3600"}})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("start collect: status %d", resp.StatusCode)
	}
	if !strings.Contains(body, "Fertig um") {
		t.Fatalf("expected a running shift: %q", truncate(body))
	}

	// Halfway through nothing has been paid out.
	gs.now = gs.now.Add(30 * time.Minute)
	_, body = gs.get("/actions")
	if strings.Contains(body, "Leergut eingesammelt") {
		t.Fatalf("shift resolved early: %q", truncate(body))
	}
	if !strings.Contains(body, "30 min") {
		t.Fatalf("expected remaining time: %q", truncate(body))
	}

	// The countdown gets the seconds left, not a timestamp.
	if !strings.Contains(body, `data-left="1801"`) {
		t.Fatalf("expected a live countdown: %q", truncate(body))
	}

	// The page schedules its own reload for the moment the shift is due.
	if !strings.Contains(body, `http-equiv="refresh" content="1801"`) {
		t.Fatalf("expected a meta refresh for the remaining 30 min: %q", truncate(body))
	}

	// After the shift the payout shows up once.
	gs.now = gs.now.Add(30 * time.Minute)
	_, body = gs.get("/actions")
	if !strings.Contains(body, "Leergut eingesammelt") {
		t.Fatalf("expected the payout: %q", truncate(body))
	}
	if !strings.Contains(body, "40 Flaschen") {
		t.Fatalf("expected 40 bottles: %q", truncate(body))
	}
	if strings.Contains(body, "http-equiv=\"refresh\"") {
		t.Fatalf("idle page still reloads itself: %q", truncate(body))
	}

	// Reloading does not pay a second time.
	_, body = gs.get("/actions")
	if strings.Contains(body, "Leergut eingesammelt") {
		t.Fatalf("payout shown twice: %q", truncate(body))
	}

	// 10 € start capital plus 10 € earned.
	_, body = gs.get("/dashboard")
	if !strings.Contains(body, "20,00 €") {
		t.Fatalf("dashboard missing new balance: %q", truncate(body))
	}
}

// TestSkillLoop walks the skill tree end to end: the page renders, training
// starts (spending the whole start capital), and completion bumps the level.
func TestSkillLoop(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.registerVerified("Leni", "leni@example.com")

	gs.get("/login")
	resp, _ := gs.post("/login", url.Values{
		"email":    {"leni@example.com"},
		"password": {"hunter22"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login: status %d", resp.StatusCode)
	}
	gs.post("/character/new", url.Values{
		"subject": {gs.subjectID("Informatik")},
		"name":    {"Leni"},
	})

	// The skill tree renders with all three skills and their costs.
	resp, body := gs.get("/skills")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /skills: status %d", resp.StatusCode)
	}
	for _, want := range []string{"Pfandblick", "Auftreten", "Konzentration", "10,00 €", "Weiterbildung"} {
		if !strings.Contains(body, want) {
			t.Fatalf("skills page missing %q: %q", want, truncate(body))
		}
	}

	// Training Pfandblick consumes the whole 10 € start capital and, being
	// a POST, lands (after redirect) on the running-training view.
	resp, body = gs.post("/skills/train", url.Values{"skill": {"geschicklichkeit"}})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("train: status %d", resp.StatusCode)
	}
	if !strings.Contains(body, "Läuft neben Arbeit und Studium") {
		t.Fatalf("expected a running training: %q", truncate(body))
	}
	if !strings.Contains(body, `data-left="`) {
		t.Fatalf("expected a live training countdown: %q", truncate(body))
	}

	// Two hours later the run completes on the next page view.
	gs.now = gs.now.Add(2 * time.Hour)
	resp, body = gs.get("/skills")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /skills after resolve: status %d", resp.StatusCode)
	}
	if strings.Contains(body, "Läuft neben Arbeit und Studium") {
		t.Fatalf("training still running after completion: %q", truncate(body))
	}
	if !strings.Contains(body, "Stufe 1 von 20") {
		t.Fatalf("expected Pfandblick level 1 of 20: %q", truncate(body))
	}
}

// TestGameLoopRequiresLogin checks the game routes are not open to anonymous visitors.
func TestGameLoopRequiresLogin(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	for _, path := range []string{"/dashboard", "/actions", "/character/new"} {
		resp, _ := gs.get(path)
		if resp.StatusCode != http.StatusSeeOther {
			t.Errorf("GET %s: status %d, want 303", path, resp.StatusCode)
		}
		if loc := resp.Header.Get("Location"); loc != "/login" {
			t.Errorf("GET %s: redirected to %q, want /login", path, loc)
		}
	}
}

// TestGameLoopUpgrade walks buying a container upgrade through the HTTP layer.
func TestGameLoopUpgrade(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.registerVerified("Uwe", "uwe@example.com")
	gs.get("/login")
	gs.post("/login", url.Values{"email": {"uwe@example.com"}, "password": {"hunter22"}})
	gs.post("/character/new", url.Values{"subject": {gs.subjectID("Informatik")}, "name": {"Uwe"}})

	// Fresh character has 10 €, the first upgrade costs 20 €: button disabled.
	_, body := gs.get("/dashboard")
	if !strings.Contains(body, "Jutebeutel kaufen, 20,00 €") {
		t.Fatalf("dashboard missing upgrade price: %q", truncate(body))
	}
	if !strings.Contains(body, "disabled") {
		t.Fatalf("unaffordable upgrade should be disabled: %q", truncate(body))
	}

	// Give the character the 20 €, reload, then buy.
	if _, err := gs.deps.DB.Exec(`UPDATE characters SET money_cents = 2000 WHERE id = (SELECT id FROM characters WHERE user_id = (SELECT id FROM users WHERE email = 'uwe@example.com'))`); err != nil {
		t.Fatalf("fund character: %v", err)
	}
	_, body = gs.get("/dashboard")
	if strings.Contains(body, "disabled") {
		t.Fatalf("affordable upgrade should be enabled: %q", truncate(body))
	}

	resp, _ := gs.post("/actions/upgrade-container", url.Values{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upgrade: status %d", resp.StatusCode)
	}

	// One tier up, money spent, ledger booked.
	_, body = gs.get("/dashboard")
	if !strings.Contains(body, "Jutebeutel") {
		t.Fatalf("dashboard missing new tier: %q", truncate(body))
	}
	if !strings.Contains(body, "0,00 €") {
		t.Fatalf("dashboard missing spent balance: %q", truncate(body))
	}
}

// TestGameLoopJob walks a working-student shift through the HTTP layer.
func TestGameLoopJob(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.registerVerified("Joni", "joni@example.com")
	gs.get("/login")
	gs.post("/login", url.Values{"email": {"joni@example.com"}, "password": {"hunter22"}})
	gs.post("/character/new", url.Values{"subject": {gs.subjectID("Informatik")}, "name": {"Joni"}})

	// The idle actions page offers both actions.
	_, body := gs.get("/actions")
	if !strings.Contains(body, "Leergut sammeln") || !strings.Contains(body, "Werkstudenten-Job") {
		t.Fatalf("actions hub missing an action: %q", truncate(body))
	}

	gs.post("/actions/start", url.Values{"kind": {"job"}, "duration": {"3600"}})
	_, body = gs.get("/actions")
	if !strings.Contains(body, "Fertig um") {
		t.Fatalf("expected a running job: %q", truncate(body))
	}

	gs.now = gs.now.Add(time.Hour)
	_, body = gs.get("/actions")
	if !strings.Contains(body, "Werkstudenten-Job erledigt") {
		t.Fatalf("expected the job payout: %q", truncate(body))
	}
	if !strings.Contains(body, "9,90 € verdient") {
		t.Fatalf("expected the job wage: %q", truncate(body))
	}

	// 10 € start capital plus 9,90 € wage.
	_, body = gs.get("/dashboard")
	if !strings.Contains(body, "19,90 €") {
		t.Fatalf("dashboard missing new balance: %q", truncate(body))
	}
}

// TestBafogLoop walks passive Förderung end to end: the toggle appears on the
// dashboard, applying activates it, and the first payout lands one period later.
func TestBafogLoop(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.registerVerified("Nora", "nora@example.com")
	gs.get("/login")
	gs.post("/login", url.Values{"email": {"nora@example.com"}, "password": {"hunter22"}})
	gs.post("/character/new", url.Values{"subject": {gs.subjectID("Informatik")}, "name": {"Nora"}})

	// Fresh character: not applied, so the dashboard offers the application.
	_, body := gs.get("/dashboard")
	if !strings.Contains(body, "Beantragen") {
		t.Fatalf("dashboard missing BAföG application: %q", truncate(body))
	}

	// Apply: the card switches to the running state.
	resp, body := gs.post("/bafog/toggle", url.Values{"enabled": {"1"}})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("apply: status %d", resp.StatusCode)
	}
	if !strings.Contains(body, "Bewilligt") {
		t.Fatalf("expected running BAföG after applying: %q", truncate(body))
	}

	// Before one period passes nothing is paid out.
	gs.now = gs.now.Add(5 * time.Hour)
	_, body = gs.get("/dashboard")
	if strings.Contains(body, "BAföG eingegangen") {
		t.Fatalf("payout before the period: %q", truncate(body))
	}

	// After one full period the payout is collected and shown once.
	gs.now = gs.now.Add(time.Hour)
	_, body = gs.get("/dashboard")
	if !strings.Contains(body, "BAföG eingegangen") {
		t.Fatalf("expected the BAföG payout: %q", truncate(body))
	}

	// Reload no longer shows the notice; the entry stays in the event log.
	_, body = gs.get("/dashboard")
	if strings.Contains(body, `role="status"`) {
		t.Fatalf("payout notice shown twice: %q", truncate(body))
	}
	if strings.Count(body, "BAföG eingegangen") != 1 {
		t.Fatalf("payout missing in the log: %q", truncate(body))
	}
}

func TestCoffeeLoop(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.registerVerified("Nora", "nora@example.com")
	gs.get("/login")
	gs.post("/login", url.Values{"email": {"nora@example.com"}, "password": {"hunter22"}})
	gs.post("/character/new", url.Values{"subject": {gs.subjectID("Informatik")}, "name": {"Nora"}})

	// Fresh character: the kiosk offers a coffee (1000 ct start covers it).
	_, body := gs.get("/skills")
	if !strings.Contains(body, "Campus-Kiosk") {
		t.Fatalf("page missing kiosk: %q", truncate(body))
	}

	// Buy: the boost turns active.
	resp, body := gs.post("/kiosk/coffee", url.Values{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("buy: status %d", resp.StatusCode)
	}
	if !strings.Contains(body, "Der Kaffee wirkt bis") {
		t.Fatalf("expected active boost after buying: %q", truncate(body))
	}

	// After the window the boost has run out and the offer is back.
	gs.now = gs.now.Add(3 * time.Hour)
	_, body = gs.get("/skills")
	if strings.Contains(body, "Der Kaffee wirkt bis") {
		t.Fatalf("boost should have expired: %q", truncate(body))
	}
	if !strings.Contains(body, "halbiert") {
		t.Fatalf("expected the coffee offer after expiry: %q", truncate(body))
	}
}

func TestCrimeLoop(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.registerVerified("Nora", "nora@example.com")
	gs.get("/login")
	gs.post("/login", url.Values{"email": {"nora@example.com"}, "password": {"hunter22"}})
	gs.post("/character/new", url.Values{"subject": {gs.subjectID("Informatik")}, "name": {"Nora"}})

	// The actions screen offers the Nebenverdienst.
	_, body := gs.get("/actions")
	if !strings.Contains(body, "Nebenverdienst") {
		t.Fatalf("actions missing the Nebenverdienst: %q", truncate(body))
	}

	// Start an hour-long shift (roll is fixed at 0.5 -> always a clean payout).
	// The client follows the redirect, so post returns the landing page.
	gs.post("/actions/start", url.Values{"kind": {"crime"}, "duration": {"3600"}})
	_, body = gs.get("/actions")
	if !strings.Contains(body, "Nebenverdienst: ") {
		t.Fatalf("expected running crime shift: %q", truncate(body))
	}

	// After the shift the payout lands.
	gs.now = gs.now.Add(2 * time.Hour)
	_, body = gs.get("/actions")
	if !strings.Contains(body, "Abgeliefert") {
		t.Fatalf("expected crime payout: %q", truncate(body))
	}
}

func truncate(s string) string {
	if len(s) > 300 {
		return s[:300] + "..."
	}
	return s
}
