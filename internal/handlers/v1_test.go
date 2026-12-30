package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"studigame/internal/game"
)

var testNow = time.Date(2026, 8, 26, 8, 0, 0, 0, time.UTC)

// student creates a character with the given state, past freshman protection.
func student(t *testing.T, conn *sql.DB, name string, money int) Character {
	t.Helper()
	char := newCharacter(t, conn, name, strings.ToLower(name)+"@example.com")
	exec(t, conn, `UPDATE characters SET money_cents = ?, container_level = 4, ects_cents = 3000 WHERE id = ?`, money, char.ID)
	return reload(t, conn, char)
}

func exec(t *testing.T, conn *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := conn.Exec(query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func reload(t *testing.T, conn *sql.DB, char Character) Character {
	t.Helper()
	got, err := CharacterForUser(conn, char.UserID, char.EditionID)
	if err != nil {
		t.Fatalf("reload %s: %v", char.Name, err)
	}
	return got
}

func count(t *testing.T, conn *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := conn.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func wantErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("got error %v, want %v", got, want)
	}
}

// Regression: the payout used to write a balance computed from a character
// loaded earlier, which undid whatever was booked in between.
func TestBafogKeepsConcurrentIncome(t *testing.T) {
	conn := testDB(t)
	char := student(t, conn, "Bela", 9000)
	char, err := SetBafog(conn, char, true, testNow)
	if err != nil {
		t.Fatal(err)
	}
	stale := char
	exec(t, conn, `UPDATE characters SET money_cents = money_cents + 3000 WHERE id = ?`, char.ID)

	later := testNow.Add(game.BafogPeriod)
	for range 2 { // the second, equally stale request must not pay again
		if _, err := CollectBafog(conn, stale, later); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := reload(t, conn, char).MoneyCents, 12000+game.BafogPayoutCents; got != want {
		t.Fatalf("money: got %d, want %d", got, want)
	}
}

func TestGraduate(t *testing.T) {
	conn := testDB(t)
	char := student(t, conn, "Gesa", 40000)
	bwl := subjectID(t, conn, "BWL")
	wantErr(t, Graduate(conn, char, bwl, testNow), ErrNotEnoughECTS)

	exec(t, conn, `UPDATE characters SET ects_cents = 18000 WHERE id = ?`, char.ID)
	exec(t, conn, `UPDATE characters SET money_cents = 24999 WHERE id = ?`, char.ID)
	wantErr(t, Graduate(conn, char, bwl, testNow), ErrNotEnoughMoney)

	exec(t, conn, `UPDATE characters SET money_cents = 40000 WHERE id = ?`, char.ID)
	exec(t, conn, `INSERT INTO character_items (character_id, item_id, quantity) VALUES (?, 1, 1)`, char.ID)
	exec(t, conn, `INSERT INTO skills (character_id, skill, level) VALUES (?, 'auftreten', 3)`, char.ID)
	if err := StartAction(conn, char, "job", time.Hour, testNow); err != nil {
		t.Fatal(err)
	}
	wantErr(t, Graduate(conn, char, bwl, testNow), ErrActionRunning)
	if err := AbortAction(conn, char, testNow); err != nil {
		t.Fatal(err)
	}

	exec(t, conn, `INSERT INTO skill_trainings (id, character_id, skill, level, started_at, ends_at, cost_cents)
		VALUES (7, ?, 'auftreten', 4, ?, ?, 90000)`, char.ID, testNow, testNow.Add(time.Hour))
	if err := Graduate(conn, char, bwl, testNow); err != nil {
		t.Fatal(err)
	}
	if refund, err := CancelSkillTraining(conn, char, 7); err != nil || refund != 0 {
		t.Fatalf("refund smuggled into the new run: %d %v", refund, err)
	}
	got := reload(t, conn, char)
	if got.Degrees != 1 || got.ECTSCents != 0 || got.MoneyCents != startCapital || got.ContainerLevel != 0 || got.SubjectName != "BWL" {
		t.Fatalf("after graduation: %+v", got)
	}
	if n := count(t, conn, `SELECT COUNT(*) FROM character_items WHERE character_id = ?`, char.ID); n != 0 {
		t.Fatalf("%d items survived", n)
	}
	levels, err := SkillLevels(conn, char.ID)
	if err != nil || levels["auftreten"] != 3 {
		t.Fatalf("skills must stay: %v %v", levels, err)
	}
	wantErr(t, Graduate(conn, got, bwl, testNow), ErrNotEnoughECTS)
}

func TestDuel(t *testing.T) {
	conn := testDB(t)
	a, b := student(t, conn, "Anna", 20000), student(t, conn, "Bert", 90000)

	fresh := newCharacter(t, conn, "Erstsem", "ersti@example.com")
	_, err := Duel(conn, a, fresh, 0, testNow)
	wantErr(t, err, ErrDuelProtected)
	_, err = Duel(conn, a, a, 0, testNow)
	wantErr(t, err, ErrDuelSelf)

	won, err := Duel(conn, a, b, 0, testNow)
	if err != nil || !won {
		t.Fatalf("duel: won=%v err=%v", won, err)
	}
	// 10 % of 900 € is above the 50 € limit.
	if got := reload(t, conn, a).MoneyCents; got != 25000 {
		t.Fatalf("winner: %d", got)
	}
	if got := reload(t, conn, b).MoneyCents; got != 85000 {
		t.Fatalf("loser: %d", got)
	}
	if got := reload(t, conn, a).Mood; got != 90 {
		t.Fatalf("mood: %d", got)
	}

	// Neither rematch nor revenge within a day, and a shield against others.
	a, b = reload(t, conn, a), reload(t, conn, b)
	_, err = Duel(conn, a, b, 0, testNow.Add(23*time.Hour))
	wantErr(t, err, ErrDuelCooldown)
	_, err = Duel(conn, b, a, 0, testNow.Add(23*time.Hour))
	wantErr(t, err, ErrDuelCooldown)
	c := student(t, conn, "Caro", 5000)
	_, err = Duel(conn, c, b, 0, testNow.Add(7*time.Hour))
	wantErr(t, err, ErrDuelCooldown)

	// The challenger pays when losing.
	if won, err := Duel(conn, c, b, 0.99, testNow.Add(9*time.Hour)); err != nil || won {
		t.Fatalf("second duel: won=%v err=%v", won, err)
	}
	if got := reload(t, conn, c).MoneyCents; got != 4500 {
		t.Fatalf("losing challenger: %d", got)
	}
}

func TestWG(t *testing.T) {
	conn := testDB(t)
	founder := student(t, conn, "Greta", 50000)
	if err := FoundWG(conn, founder, "Zimmer 12", testNow); err != nil {
		t.Fatal(err)
	}
	founder = reload(t, conn, founder)
	if founder.WGID == 0 || founder.MoneyCents != 45000 {
		t.Fatalf("founder: %+v", founder)
	}
	poor := student(t, conn, "Paul", 100)
	wantErr(t, FoundWG(conn, poor, "Palast", testNow), ErrNotEnoughMoney)
	if n := count(t, conn, `SELECT COUNT(*) FROM wgs`); n != 1 {
		t.Fatalf("failed founding left a WG behind: %d", n)
	}
	wantErr(t, FoundWG(conn, student(t, conn, "Nora", 9000), "zimmer 12", testNow), ErrWGNameTaken)

	// Six rooms, the seventh person stays outside.
	var members []Character
	for i := range game.WGMaxMembers {
		c := student(t, conn, fmt.Sprintf("Mit%d", i), 1000)
		err := JoinWG(conn, c, founder.WGID, testNow.Add(time.Duration(i)*time.Minute))
		if i == game.WGMaxMembers-1 {
			wantErr(t, err, ErrWGFull)
		} else if err != nil {
			t.Fatal(err)
		}
		members = append(members, reload(t, conn, c))
	}

	// Cash box and upgrades.
	wantErr(t, DepositWG(conn, founder, -500), ErrBadAmount)
	wantErr(t, BuyWGUpgrade(conn, founder, "router", testNow), ErrNotEnoughMoney)
	wantErr(t, BuyWGUpgrade(conn, founder, "cash_cents", testNow), ErrWGNotFound)
	if err := DepositWG(conn, founder, 10000); err != nil {
		t.Fatal(err)
	}
	if err := BuyWGUpgrade(conn, members[0], "router", testNow); err != nil {
		t.Fatal(err)
	}
	wg, err := WGByID(conn, founder.WGID, founder.EditionID)
	if err != nil || wg.CashCents != 10000-game.WGUpgradeCostCents(0) || wg.Levels["router"] != 1 || wg.Members != 6 {
		t.Fatalf("wg: %+v %v", wg, err)
	}

	// Only the main tenant kicks and closes the door.
	wantErr(t, KickFromWG(conn, members[0], members[1].ID, testNow), ErrNotFounder)
	wantErr(t, SetWGOpen(conn, members[0], false), ErrNotFounder)
	if err := KickFromWG(conn, founder, members[1].ID, testNow); err != nil {
		t.Fatal(err)
	}
	if err := SetWGOpen(conn, founder, false); err != nil {
		t.Fatal(err)
	}
	wantErr(t, JoinWG(conn, members[1], founder.WGID, testNow), ErrWGFull)

	// Deleting the founder's account hands the lease to the longest-standing member.
	if err := DeleteUser(conn, founder.UserID); err != nil {
		t.Fatal(err)
	}
	wg, err = WGByID(conn, founder.WGID, founder.EditionID)
	if err != nil || wg.FounderID != members[0].ID {
		t.Fatalf("heir: %+v %v", wg, err)
	}
	for _, m := range []Character{members[0], members[2], members[3], members[4]} {
		if err := LeaveWG(conn, m); err != nil {
			t.Fatal(err)
		}
	}
	if n := count(t, conn, `SELECT COUNT(*) FROM wgs`); n != 0 {
		t.Fatalf("empty WG still exists: %d", n)
	}
}

func TestMessagesBlockAndReport(t *testing.T) {
	conn := testDB(t)
	a, b, c := student(t, conn, "Ada", 0), student(t, conn, "Ben", 0), student(t, conn, "Cem", 0)
	if err := SendMessage(conn, a, b, "Hast du das Skript?", testNow); err != nil {
		t.Fatal(err)
	}
	wantErr(t, SendMessage(conn, a, b, "  ", testNow), ErrMessageInvalid)
	wantErr(t, SendMessage(conn, a, b, strings.Repeat("x", maxMessageRunes+1), testNow), ErrMessageInvalid)
	if n, err := UnreadMessages(conn, b.ID); err != nil || n != 1 {
		t.Fatalf("unread: %d %v", n, err)
	}
	thread, err := Thread(conn, b.ID, a.ID)
	if err != nil || len(thread) != 1 {
		t.Fatalf("thread: %v %v", thread, err)
	}
	if n, _ := UnreadMessages(conn, b.ID); n != 0 {
		t.Fatalf("still unread: %d", n)
	}

	// Only the recipient can report a message, not someone guessing ids.
	if _, err := Report(conn, c, a, thread[0].ID, testNow); !errors.Is(err, ErrCharacterNotFound) {
		t.Fatalf("outsider report: %v", err)
	}
	if body, err := Report(conn, b, a, thread[0].ID, testNow); err != nil || body != "Hast du das Skript?" {
		t.Fatalf("report: %q %v", body, err)
	}

	if err := SetBlocked(conn, b.ID, a.ID, true); err != nil {
		t.Fatal(err)
	}
	wantErr(t, SendMessage(conn, a, b, "Hallo?", testNow), ErrBlocked)

	// Deleting an account leaves nothing personal behind.
	if err := DeleteUser(conn, a.UserID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"messages", "reports", "blocks"} {
		if n := count(t, conn, `SELECT COUNT(*) FROM `+table); n != 0 {
			t.Errorf("%s: %d rows left", table, n)
		}
	}
}

func TestHighscoreCountsDegreesFirst(t *testing.T) {
	conn := testDB(t)
	a, b := student(t, conn, "Alt", 0), student(t, conn, "Neu", 0)
	exec(t, conn, `UPDATE characters SET degrees = 1, ects_cents = 0 WHERE id = ?`, a.ID)
	exec(t, conn, `UPDATE characters SET ects_cents = 17900 WHERE id = ?`, b.ID)
	for char, want := range map[int64]int{a.ID: 1, b.ID: 2} {
		c, err := OtherCharacter(conn, char, a.EditionID)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := StudyRank(conn, c); err != nil || got != want {
			t.Errorf("rank of %s: %d, want %d (%v)", c.Name, got, want, err)
		}
	}
}

// login registers, verifies and logs in a player with a character.
func (gs *gameLoopServer) login(name string) Character {
	gs.t.Helper()
	email := strings.ToLower(name) + "@example.com"
	gs.registerVerified(name, email)
	gs.get("/login")
	gs.post("/login", url.Values{"email": {email}, "password": {"hunter22"}})
	gs.post("/character/new", url.Values{"subject": {gs.subjectID("Jura")}, "name": {name}})
	var userID int64
	if err := gs.deps.DB.QueryRow(`SELECT id FROM users WHERE email = ?`, email).Scan(&userID); err != nil {
		gs.t.Fatal(err)
	}
	char, err := AnyCharacterForUser(gs.deps.DB, userID)
	if err != nil {
		gs.t.Fatal(err)
	}
	return char
}

var formTag = regexp.MustCompile(`(?s)<form.*?</form>`)

// Every page renders in full in the states that change its content, each form
// carries the CSRF token, and nothing needs what the CSP forbids.
func TestPagesRender(t *testing.T) {
	gs := newGameLoopServer(t)
	check := func(path string) {
		t.Helper()
		resp, body := gs.get(path)
		if resp.StatusCode != http.StatusOK || !strings.Contains(body, "</html>") {
			t.Errorf("GET %s: status %d", path, resp.StatusCode)
		}
		for _, form := range formTag.FindAllString(body, -1) {
			if !strings.Contains(form, `name="csrf_token"`) {
				t.Errorf("GET %s: form without CSRF token: %.120s", path, form)
			}
		}
		for _, bad := range []string{` style="`, "<script>", " onclick=", "<no value>", "ZgotmplZ"} {
			if strings.Contains(body, bad) {
				t.Errorf("GET %s: contains %q", path, bad)
			}
		}
	}
	for _, path := range []string{"/", "/hilfe", "/impressum", "/datenschutz", "/register", "/login", "/reset-password", "/reset-password/confirm?token=x", "/verify?token=x"} {
		check(path)
	}

	conn := gs.deps.DB
	other := student(t, conn, "Olga", 20000)
	me := gs.login("Mia")
	pages := []string{
		"/dashboard", "/kasse", "/actions", "/klausur", "/skills", "/shop", "/highscore", "/highscore?liste=wg", "/highscore?liste=spenden",
		"/post", "/wg", "/konto", "/hilfe", playerPath(me.ID), playerPath(other.ID), fmt.Sprintf("/post/%d", other.ID),
	}
	checkAll := func() {
		t.Helper()
		for _, path := range pages {
			check(path)
		}
	}
	checkAll() // empty state

	// Everything filled: WG, mail, running shift and training, items, BAföG.
	exec(t, conn, `UPDATE characters SET money_cents = 90000, container_level = 4, ects_cents = 4000 WHERE id = ?`, me.ID)
	if err := FoundWG(conn, other, "Kellerkinder", testNow); err != nil {
		t.Fatal(err)
	}
	gs.post("/wg/einziehen", url.Values{"wg": {fmt.Sprint(reload(t, conn, other).WGID)}})
	gs.post("/wg/brett", url.Values{"body": {"<script>alert(1)</script>"}})
	gs.post("/wg/kasse", url.Values{"euros": {"100"}})
	gs.post("/wg/ausbauen", url.Values{"upgrade": {"router"}})
	gs.post(fmt.Sprintf("/post/%d", other.ID), url.Values{"body": {"Moin"}})
	gs.post("/shop/purchase", url.Values{"item_id": {"1"}})
	gs.post("/bafog/toggle", url.Values{"enabled": {"1"}})
	gs.post("/skills/train", url.Values{"skill": {"auftreten"}})
	gs.post("/actions/start", url.Values{"kind": {"klausur"}, "duration": {"3600"}})
	if err := SendMessage(conn, other, reload(t, conn, me), "Wer hat meinen Käse gegessen", testNow); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]int{
		`SELECT COUNT(*) FROM characters WHERE wg_id IS NOT NULL`:   2,
		`SELECT COUNT(*) FROM messages`:                             4,
		`SELECT router FROM wgs`:                                    1,
		`SELECT COUNT(*) FROM character_items`:                      1,
		`SELECT COUNT(*) FROM actions WHERE resolved_at IS NULL`:    1,
		`SELECT COUNT(*) FROM characters WHERE bafog_next_at <> ''`: 1,
	} {
		if got := count(t, conn, query); got != want {
			t.Errorf("%s = %d, want %d", query, got, want)
		}
	}
	checkAll()

	// Thesis ready.
	gs.now = gs.now.Add(2 * time.Hour)
	exec(t, conn, `UPDATE characters SET ects_cents = 18000, degrees = 1 WHERE id = ?`, me.ID)
	checkAll()

	for _, path := range []string{"/gibtsnicht", "/spieler/99999", "/spieler/abc"} {
		if resp, _ := gs.get(path); resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", path, resp.StatusCode)
		}
	}
}

func TestPostNeedsCSRF(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.login("Mia")
	for _, path := range []string{"/actions/start", "/klausur/abschluss", "/wg/gruenden", "/konto/loeschen", "/spieler/1/duell"} {
		resp, err := gs.client.PostForm(gs.server.URL+path, url.Values{})
		if err != nil {
			t.Fatal(err)
		}
		readBody(t, resp)
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("POST %s without token: status %d, want 403", path, resp.StatusCode)
		}
	}
}

func TestDeleteAccountNeedsPassword(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.login("Mia")
	gs.post("/konto/loeschen", url.Values{"current": {"wrong"}})
	if n := count(t, gs.deps.DB, `SELECT COUNT(*) FROM users`); n != 1 {
		t.Fatal("deleted with a wrong password")
	}
	gs.post("/konto/loeschen", url.Values{"current": {"hunter22"}})
	for _, table := range []string{"users", "characters", "ledger", "events", "sessions"} {
		if n := count(t, gs.deps.DB, `SELECT COUNT(*) FROM `+table); n != 0 {
			t.Errorf("%s: %d rows left", table, n)
		}
	}
}

func TestBannedPlayerIsLoggedOut(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.login("Mia")
	exec(t, gs.deps.DB, `UPDATE users SET banned = TRUE`)
	if _, body := gs.get("/dashboard"); !strings.Contains(body, "Passwort vergessen?") {
		t.Fatal("banned player still plays")
	}
}

func TestRegisterNeedsInviteCode(t *testing.T) {
	gs := newGameLoopServer(t)
	gs.deps.Config.InviteCode = "mensa"
	gs.get("/register")
	form := url.Values{"name": {"Udo"}, "email": {"udo@example.com"}, "password": {"hunter22"}, "city": {"Köln"}, "invite": {"falsch"}}
	gs.post("/register", form)
	if n := count(t, gs.deps.DB, `SELECT COUNT(*) FROM users`); n != 0 {
		t.Fatal("registered with a wrong invite code")
	}
	form.Set("invite", "mensa")
	gs.post("/register", form)
	if n := count(t, gs.deps.DB, `SELECT COUNT(*) FROM users`); n != 1 {
		t.Fatal("the right invite code was refused")
	}
}

func TestBanEndsTenancyAndHidesMessages(t *testing.T) {
	conn := testDB(t)
	bad, good := student(t, conn, "Spam", 20000), student(t, conn, "Gut", 20000)
	if err := FoundWG(conn, bad, "Bude", testNow); err != nil {
		t.Fatal(err)
	}
	bad = reload(t, conn, bad)
	if err := JoinWG(conn, good, bad.WGID, testNow); err != nil {
		t.Fatal(err)
	}
	if err := SendMessage(conn, bad, good, "Kauf jetzt", testNow); err != nil {
		t.Fatal(err)
	}
	wantErr(t, SetBanned(conn, "Niemand", true), ErrCharacterNotFound)
	if err := SetBanned(conn, "spam", true); err != nil {
		t.Fatal(err)
	}
	if n, err := UnreadMessages(conn, good.ID); err != nil || n != 0 {
		t.Fatalf("unread: %d %v", n, err)
	}
	if inbox, err := Inbox(conn, good.ID); err != nil || len(inbox) != 0 {
		t.Fatalf("inbox: %v %v", inbox, err)
	}
	wg, err := WGByID(conn, bad.WGID, bad.EditionID)
	if err != nil || wg.FounderID != good.ID || wg.Members != 1 {
		t.Fatalf("wg: %+v %v", wg, err)
	}

	// The stale tenant can neither pay in, nor buy, nor post.
	wantErr(t, DepositWG(conn, bad, 1000), ErrWGNotFound)
	if got := reload(t, conn, bad).MoneyCents; got != bad.MoneyCents {
		t.Fatalf("money lost: %d, had %d", got, bad.MoneyCents)
	}
	exec(t, conn, `UPDATE wgs SET cash_cents = 100000`)
	wantErr(t, BuyWGUpgrade(conn, bad, "router", testNow), ErrWGNotFound)
	if n := count(t, conn, `SELECT cash_cents FROM wgs`); n != 100000 {
		t.Fatalf("cash: %d", n)
	}
	wantErr(t, PostToWG(conn, bad, "Hallo", testNow), ErrWGNotFound)
}

func TestOpenWGsOnlyListsFreeRooms(t *testing.T) {
	conn := testDB(t)
	for _, name := range []string{"Offen", "Zu"} {
		if err := FoundWG(conn, student(t, conn, name, 20000), "WG "+name, testNow); err != nil {
			t.Fatal(err)
		}
	}
	exec(t, conn, `UPDATE wgs SET open = FALSE WHERE name = 'WG Zu'`)
	list, err := OpenWGs(conn, 1, 50)
	if err != nil || len(list) != 1 || list[0].Name != "WG Offen" {
		t.Fatalf("offers: %+v %v", list, err)
	}
}

// Someone who was away for days competes rested, not in the mood they left in.
func TestChallengeSettlesDefender(t *testing.T) {
	gs := newGameLoopServer(t)
	conn := gs.deps.DB
	other, me := student(t, conn, "Olga", 20000), gs.login("Mia")
	exec(t, conn, `UPDATE characters SET ects_cents = 3000, money_cents = 9000 WHERE id = ?`, me.ID)
	exec(t, conn, `UPDATE characters SET mood = 0, mood_at = ? WHERE id = ?`, gs.now.Add(-72*time.Hour).UTC().Format(time.RFC3339Nano), other.ID)
	gs.post(playerPath(other.ID)+"/duell", url.Values{})
	if n := count(t, conn, `SELECT COUNT(*) FROM duels`); n != 1 {
		t.Fatalf("duels: %d", n)
	}
	if got := reload(t, conn, other).Mood; got != 100 {
		t.Fatalf("defender mood: %d", got)
	}
}

func TestPassiveOverflowIsReported(t *testing.T) {
	conn := testDB(t)
	char := student(t, conn, "Sax", 0)
	exec(t, conn, `INSERT INTO character_items (character_id, item_id, quantity) VALUES (?, 12, 1)`, char.ID)
	capacity, err := capacityOf(conn, char)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, conn, `UPDATE characters SET money_cents = ?, passive_paid_at = ? WHERE id = ?`,
		capacity, testNow.Add(-24*time.Hour).Format(time.RFC3339Nano), char.ID)
	if err := SettleRest(conn, char, testNow); err != nil {
		t.Fatal(err)
	}
	events, err := RecentEvents(conn, char.ID, 5)
	if err != nil || len(events) != 1 || !strings.Contains(events[0].Detail, "Spendentopf") {
		t.Fatalf("events: %+v %v", events, err)
	}
}
