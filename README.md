# Studigame

Browser-Game im Geist von Pennergame, aber eigenständig: Studentenleben statt
Obdachlosigkeit. Go, server-rendered, SQLite, kein JS-Build. Spielwelt ist eine
fiktive Uni-Stadt, Studienfach übernimmt die Rolle des Klassensystems.

| Dokument | Inhalt |
| --- | --- |
| [studigame-plan.md](./studigame-plan.md) | Konzept, Architektur, Phasenplan |
| [ROADMAP.md](./ROADMAP.md) | was als Nächstes ansteht |
| [CHANGELOG.md](./CHANGELOG.md) | was sich geändert hat |
| [CLAUDE.md](./CLAUDE.md) | Arbeitsanweisungen für Coding-Agents |

## Stand

**v1 Beta: spielbar von der Registrierung bis zum Abschluss.** Offen sind nur
Aufgaben außerhalb des Codes (Domain, Server, Mail, Rechtstexte, siehe
[ROADMAP.md](./ROADMAP.md)).

| Bereich | Was es gibt |
| --- | --- |
| Ziel | 180 ECTS in sechs Semestern, Abschlussarbeit, danach neues Studium mit Titel und dauerhaft 10 % mehr Ertrag (höchstens fünfmal) |
| Schichten | Leergut (Pfandkurs je Wochentag), Werkstudenten-Job (Lohn steigt je Semester), Nebenverdienst (Risiko), Lernen; 15 Minuten bis 8 Stunden, abbrechbar |
| Geld | Behälter in fünf Stufen, Überlauf in den Spendentopf, BAföG, Shop, Kiosk, Weiterbildung, Kontoauszug |
| Andere Leute | Highscore (Studium, WGs, Spenden), Profile, private Nachrichten, WGs mit Kasse, Ausbau und Zetteln, Notenkonkurrenz |
| Schutz | Erstsemester-Schutz, Duell-Pausen, Post ablehnen, Melden, Sperren über die Kommandozeile |
| Konto | Double-Opt-In, Passwort ändern und zurücksetzen, Account löschen, optionaler Einladungscode |

Beim Seitenaufruf wird nachgerechnet, was inzwischen fällig ist. Es läuft kein
Hintergrundjob außer dem Aufräumen abgelaufener Daten.

**Aussehen:** Browsergame von 2007, betrieben von einem Prüfungsamt. Kästen mit
Titelbalken, linierte Tabellen, Verdana, keine runden Ecken. Pixel-Avatare
entstehen aus der Charakter-ID, der Geld-Behälter füllt sich sichtbar. Eine
handgeschriebene CSS-Datei, kein Build. Hell und dunkel.

## Entwicklung

```
cp .env.example .env
make              # zeigt die verfügbaren Ziele (Standardziel)
make run          # startet lokal auf :8410, Mails landen im Log
make test
make ci           # Formatierung, vet, Lint, Tests und Schwachstellencheck
```

`golangci-lint` und `govulncheck` sind als Go-Tools in `go.mod` versioniert und werden
über `go tool` ausgeführt; eine separate Installation ist nicht nötig.

`TestPacing` spielt ein ganzes Studium mit den echten Regeln durch. Wer an Zahlen
dreht, sieht dort sofort die neue Studiendauer:
`go test ./internal/handlers -run Pacing -v`.

Pull Requests nach `main` prüfen Branch-Namen und PR-Titel mit einem Bash-Skript
auf das vereinbarte Format. Der PR-Titel ist die Vorlage für den Squash-Commit;
einzelne Commits im Feature-Branch werden nicht geprüft. Dafür sind keine npm-
Abhängigkeiten oder Commitlint nötig.

## Deploy

```
cp .env.example .env      # APP_ENV=production und alle Werte darunter setzen
docker compose up -d --build
```

Caddy holt das TLS-Zertifikat für `SITE_DOMAIN` selbst. Mit `APP_ENV=production`
startet der Server nur, wenn SMTP, Absender, Domain und Betreiberdaten gesetzt
sind, und nennt sonst, was fehlt. Impressum und Datenschutzerklärung füllen sich
aus `.env`; die Texte sind ein Entwurf und vor dem Start zu prüfen.

| Aufgabe | Befehl |
| --- | --- |
| Backup (Cron, 14 Tage Aufbewahrung) | `scripts/backup.sh` |
| Meldungen ansehen | `docker compose exec app ./server reports` |
| Person sperren, entsperren | `docker compose exec app ./server ban NAME`, `unban NAME` |

Zurückspielen: App stoppen, Backup als `/data/studigame.db` ins Volume kopieren,
`studigame.db-wal` und `studigame.db-shm` dort löschen, App starten. Die Datei muss
dem Nutzer `app` (UID 10001) gehören.

## Struktur

```
cmd/server/           main, Wartungsbefehle (admin.go)
internal/config/      Env-Vars, Prüfung für den Produktivbetrieb
internal/db/          SQLite, Migrationen, Backup, Aufbewahrungsfristen
internal/auth/        Sessions, CSRF, Registrierung/Login/Reset, Mailversand
internal/httpx/       Rate-Limit, Security-Header, Panic-Recovery
internal/game/        reine Spielregeln, ohne DB und ohne Uhr
internal/handlers/    routes.go (alle Routen), *_store.go (Aktionen), *_handlers.go (HTTP)
internal/web/         Rendering, Icons, Avatare und Behälter als SVG
internal/web/components/  Layout und wiederverwendete Bausteine
internal/web/templates/   eine Datei pro Seite
static/               app.css, game.js (Countdown), theme.js, Bilder, Manifest
deploy/               Caddyfile
```

## Mitarbeiten

Diese README ist die Dokumentation des Projekts und wird **mit jeder Änderung
mitgezogen**, nicht hinterher. Konkret gehört zu jeder Aufgabe:

1. `go build ./... && go vet ./... && go test ./...` grün
2. README anpassen, wenn sich Struktur, Kommandos, Env-Vars oder Funktionsumfang ändern
3. Eintrag in `CHANGELOG.md` unter `[Unreleased]`
4. erledigte Punkte in `ROADMAP.md` abhaken

Nach Abschluss einer Phase zusätzlich: Abschnitt „Stand“ auf die neue Phase heben.
Die ausführlichen Regeln stehen in [CLAUDE.md](./CLAUDE.md).
