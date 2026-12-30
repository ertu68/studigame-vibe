# Changelog

Alle nennenswerten Änderungen an diesem Projekt.

Format nach [Keep a Changelog](https://keepachangelog.com/de/1.1.0/),
Versionierung nach [SemVer](https://semver.org/lang/de/).

Bis zum ersten öffentlichen Launch steht alles unter `[Unreleased]`.

## [Unreleased]

### Geändert

- **Neues Aussehen**: Browsergame von 2007 statt App-Look, mit Kästen, Tabellen, Pixel-Campus im Kopf, gezeichneten Avataren und einem Geld-Behälter, der sich sichtbar füllt.
- **ECTS lohnen sich**: Jedes bestandene Semester (30 ECTS) erhöht den Stundenlohn und den Nebenverdienst. Lernen bringt 1 statt 0,25 ECTS pro Stunde, dazu entscheidet eine Note über die Punkte.
- **Balancing**: Kurze Leergut-Runden bringen mehr pro Stunde als lange, der Pfandkurs hängt vom Wochentag ab, der Job startet bei 9 €.
- **Studienfächer** haben jeweils einen klaren Vorteil, der bei der Auswahl dabeisteht. BWL hatte vorher keinen.
- **Schichten starten mit einem Klick** auf die Länge, der erwartete Ertrag steht auf dem Knopf.
- **Skill „Lerneffizienz“ heißt Pfandblick**, weil er mehr Leergut bringt und nichts mit Lernen zu tun hat.
- **Bestätigungslink** führt auf eine Seite mit Knopf, damit Mail-Vorschauen den Link nicht verbrauchen.
- **Produktivstart** bricht ab, wenn SMTP, Domain oder Betreiberdaten fehlen.
- **Go 1.27.5** und aktuelle Abhängigkeiten, ohne bekannte Schwachstellen.
- **Makefile-Prüfungen**: `make fmt-check` bricht jetzt mit einer Dateiliste ab,
  wenn Go-Dateien nicht formatiert sind; `make` zeigt standardmäßig die verfügbaren Ziele.
  Lint und Schwachstellenprüfung verwenden versionierte Go-Tools aus `go.mod`.
- **DevOps-Leitfaden neu aufgebaut**: sechs Phasen von CI bis Kubernetes, jeder Schritt mit Hintergrund, Hinweisen und prüfbarem Fertig-Kriterium statt fertiger Lösungen.
- **Git-Konfiguration**: `.gitattributes` normalisiert erkannte Textdateien; `.editorconfig` setzt LF und Editor-Standards.
- **Konventionsprüfung** läuft nach einer Änderung des Pull-Request-Titels erneut.
- **CI prüft Branch-Namen und PR-Titel** auf einfache Conventional-Commits-Formate; einzelne Commits im Feature-Branch bleiben frei, ohne Node.js-Abhängigkeit.
- **DevOps-Leitfaden** empfiehlt für den VPS Hetzner CX23 mit Ubuntu 26.04 LTS statt ARM, um Kompatibilitäts-Überraschungen zu vermeiden.
- **Namenslänge** zählt Zeichen statt Bytes (Umlaute).
- **Stimmung erholt sich**: +5 pro Stunde ohne laufende Schicht (Startwert).
- **Shop-Effekte wirken**: Wohnung und Fahrrad erhöhen die Behälterkapazität, Instrumente und Studentenausweis zahlen stündlich (maximal 24 Stunden am Stück), das Notebook senkt die Erschöpfung.
- **BAföG-Passivbetrag** gesenkt: 20,00 € statt 30,00 € alle 6 Stunden, Abstand zum Job bleibt sichtbar.
- **Aktionen mit Ort**: Sammeln (Mensa-Hinterhof), Job (Campus-Bibliothek) und Nebenverdienst (Kneipenviertel) nennen jetzt ihren Ort als Text.

### Behoben

- **BAföG** überschreibt keine gleichzeitig eingegangenen Beträge mehr.
- **Backup** kopiert die laufende Datenbank vollständig; vorher war die Kopie unbrauchbar.
- **Neustart** des Servers dauert keine Minute mehr, das Beenden blieb vorher meist hängen.
- **Docker-Start** mit der Beispiel-Konfiguration liefert die Seite statt „502“.
- **Abschluss** nimmt kein Geld mehr über eine abgebrochene Weiterbildung ins neue Studium mit.
- **Notenkonkurrenz** rechnet Erholung und fertige Schichten beider Seiten vorher ab.
- **Spendentopf**: Überlauf aus Nebeneinkünften und Notenkonkurrenz steht jetzt im Protokoll.
- **WG**: Einzahlen, Ausbauen und Zettel prüfen, ob man noch dort wohnt. „Zimmer gesucht“ zeigt nur WGs mit freiem Zimmer.
- **Sperren** beendet das Mietverhältnis und blendet Nachrichten der gesperrten Person aus.
- **Wartungsbefehle** neben dem laufenden Server scheitern nicht mehr an einer gesperrten Datenbank.
- **Passwort-Reset** verschickt höchstens eine Mail pro Minute; alte Links verfallen mit jeder Passwortänderung.
- **Mailversand** hat eine Zeitgrenze, unterstützt Port 465 und kodiert Umlaute korrekt.

- **CI-Linting**: Rückgabefehler werden behandelt; statische Inline-Icons maskieren CSS-Klassen jetzt für HTML.
- **Login verrät keine Konten mehr**: unbekannte E-Mail, falsches Passwort und unbestätigtes Konto sehen gleich aus und brauchen gleich lang. „Unbestätigt“ erfährt nur, wer das richtige Passwort kennt.
- **Bestätigungsmail erneut senden** (Login und Registrierungsseite, höchstens eine pro Minute).
- **Passwort-Reset und E-Mail-Bestätigung** verbrauchen ihren Token atomar, auch abgelaufene Tokens werden gelöscht.
- **Logs** enthalten keine E-Mail-Adressen, Namen oder Tokens mehr.
- **Passwörter** über 72 Byte werden mit Hinweis abgelehnt statt still abgeschnitten; Formular-Bodys sind auf 64 KiB begrenzt.
- **Zeiten** in der Datenbank sind immer UTC, unabhängig von der Zeitzone des Servers.
- **Geld-Races**: Alle Buchungen laufen über eine relative Abbuchung mit Deckungsprüfung (`postMoney`). Doppelklick auf Upgrade, Shop oder Abbruch einer Weiterbildung zahlt nichts mehr doppelt aus oder ab.
- **BAföG-Kappung**: Verpasste Perioden über dem Limit verfallen, ein Reload holt sie nicht mehr nach.
- **Weiterbildung**: Ein fälliges Training wird vor dem nächsten Start abgerechnet, das Level stimmt.
- **ECTS** landen nicht mehr im Geld-Ledger, sondern getrennt am Charakter.
- **Shop-Tests korrigiert**: Konflikte mit bestehenden Datenbankmigrationen behoben, um UNIQUE-Constraint-Verletzungen zu vermeiden
- **Migrationsskripte angepasst**: Goose-spezifische Kommentare entfernt, um Kompatibilität mit dem bestehenden Migrationssystem sicherzustellen

### Entfernt

- **Warteliste**: Die Registrierung ist offen, die Tabelle wird gelöscht.
- **htmx, Alpine.js und Tailwind**: Es reichen eine CSS-Datei und zwei kleine Skripte.

### Hinzugefügt

- **Abschluss**: Mit 180 ECTS und 250 € gibt es Titel und dauerhaft 10 % mehr Ertrag, danach beginnt ein neues Studium.
- **Highscore** für Studium, WGs und Spenden, dazu Profile aller Spieler.
- **WGs** für bis zu sechs Leute mit gemeinsamer Kasse, drei Ausbauten und Zetteln am Kühlschrank.
- **Notenkonkurrenz**: Noten vergleichen, wer verliert, zahlt 10 % des Bargelds, höchstens 50 €. Erstsemester sind geschützt.
- **Nachrichten** zwischen Spielern, mit Ablehnen und Melden.
- **Übersicht „Was los war“**, Laufzettel für den Einstieg, Kontoauszug und Hilfeseite.
- **Schicht abbrechen**, ohne Ergebnis.
- **Sechs neue Dinge im Shop**, zwei davon helfen beim Lernen.
- **Konto-Seite**: Passwort ändern und Account löschen.
- **Impressum und Datenschutzerklärung** als Entwurf, gefüllt aus der Konfiguration.
- **Einladungscode** für eine geschlossene Beta.
- **Wartungsbefehle** für Backup, Meldungen und Sperren.

- **CI-Linting**: Go-Code wird zusätzlich mit `golangci-lint` und den Lintern `errcheck`, `gosec` und `staticcheck` geprüft.
- **ECTS-Stand** auf Dashboard und Klausur-Seite.
- **Campus-Shop**: Breiter Shop mit Ausrüstung, Instrumenten und Wohnung.
  Spieler können Geld ausgeben, um passive Einkommensquellen zu erhalten oder
  ihren Behälter zu erweitern. Der Shop enthält drei Kategorien:
  - Ausrüstung: Items wie Studentenausweis, Notebook, Fahrrad
  - Instrumente: Musikinstrumente für passives Einkommen (Straßengeschäfte)
  - Wohnung: Fortschreitende Unterkünfte mit steigender Kapazität
  Items werden in der Datenbank gespeichert und können einmalig gekauft werden.
  Effekte werden automatisch berechnet und auf das Gameplay angewendet.

- **Vierte Aktion: Klausurvorbereitung (ECTS-Production)**: Nach dem
  Skillsystem kann der Charakter ECTS-Punkte durch Klausurvorbereitung sammeln.
  Die Auszahlung ist zeitbasiert (0.25 ECTS/h bei voller Konzentration),
  skaliert mit Laune und wird durch den Konzentration-Skill verstärkt.
  Das System ist analog zu den anderen Aktionen gebaut: eine offene Schicht
  blockiert den Charakter, die Auszahlung erfolgt am Ende, ein Skill-Bonus
  wird beim Start eingefroren. Die ECTS-Punkte werden in der Datenbank als
  Integer-Cents gespeichert (123 = 1.23 ECTS) für exakte Arithmetik.

### Behoben

- **Behälter-Upgrade konnte softlocken**: Stufe 1 (Jutebeutel) fasste nur
  50,00 €, das Upgrade auf Stufe 2 (Rucksack) kostete aber 69,64 € — ohne
  externes Einkommen (BAföG) unerreichbar. Jutebeutel fasst jetzt 80,00 €.
  Alle Upgrade-Preise runden zudem auf volle Euro (`70,00 €` statt `69,64 €`).
- **`SITE_NAME` aus `.env` griff lokal nicht**: `make run` und `go run` lasen
  `.env` nie ein (nur `docker-compose` tat das über `env_file`), lokale
  Entwicklung zeigte deshalb immer den Platzhalter „TODO-Name". `make run`
  lädt `.env` jetzt selbst.
- **Behälter-Stufen-Badge unklar**: Das „L1"-Badge in der Statusleiste zeigte
  ein Box-Icon ohne erkennbaren Bezug. Zeigt jetzt „Stufe 1" mit
  Rucksack-Icon und vollem Stufennamen im Tooltip.

### Hinzugefügt

- **Laufende Aktivität in der Statusleiste**: Eine offene Schicht
  (Sammeln/Job/Nebenverdienst) oder laufende Weiterbildung erscheint jetzt
  als Badge in der Statusleiste, nicht mehr nur auf der jeweiligen Unterseite.

- **Skillbaum (Weiterbildung)**: Drei Skills — Lerneffizienz (mehr Leergut),
  Auftreten (bessere Job-Bezahlung), Konzentration (schnellere
  Weiterbildungen). Ein Weiterbildungs-Slot pro Charakter, Kosten werden vorab
  abgebucht, Abbruch erstattet 80 %. Die Kostenkurve ist überlinear
  (`Basis × Stufe^1.8`), Studienfächer differenzieren Kosten und Dauer.
  Der Skill-Bonus wird beim Start einer Aktion eingefroren. Erreichbar über
  „Lernen“ in der Bottom-Navigation.
- **BAföG als passives Grundeinkommen**: nach dem Beantragen (Knopf auf dem
  Dashboard) trifft alle 6 Stunden ein fester Betrag (30,00 €) in den Behälter
  — ohne Schicht, ohne Laune-Kosten. Überlauf geht wie jedes Einkommen in den
  Spendentopf. Ein 4-Perioden-Grenzwert verhindert, dass ein vernachlässigter
  Account eine Wochen-Auszahlung anspart; die Auszahlungs-Phase bleibt an der
  ursprünglichen Kadenz verankert (Booking, Ledger und Pointer in einer
  Transaktion, sodass ein Neuladen nicht doppelt zahlt).
- **Campus-Kiosk: Kaffee-Boost**: Ein Kaffee (2,00 €) auf dem Dashboard
  halbiert für zwei Stunden die Dauer einer Weiterbildung (temporärer
  Konzentrations-Boost, Mechanik nach dem Plan „Kaffee statt Promille").
  Mehrere Käufe stapeln das Fenster; Ledger-Buchung und Boost-Pointer liegen in
  einer Transaktion. Verbrauchter Boost ist die erste Verwendung des
  `caffeine_until`-Felds.
- **Dritte Aktion: Nebenverdienst (Verbrechen)**: Eine Hausarbeit ghostwriten
  oder einen Spickzettel verticken — höherer Stundenlohn als der Job (15 €/h
  statt 8 €/h), dafür 30 % Risiko, erwischt zu werden. Ein drohender Schlag
  kürzt die Kohle auf ein Viertel und kostet doppelt Laune; sauber läuft die
  Auszahlung voll. Risiko wird erst beim Auflösen gewürfelt, Skill-neutral im
  MVP (Taschendiebstahl/Stressresistenz sind aufgeschoben).

### Geändert

- **Komplettes UI auf neues Studigame-Design („Studigame-Look")**: Modern-
  minimal statt Pennergame-Braun/Gold/Grün, Indigo+Lime-Akzente, neutrales
  Slate. Neues Light/Dark-Thema mit Toggle in der Statusleiste (`localStorage`),
  Icons als inline Lucide-SVGs (Haus, Geldbörse, Kaffee, …), Statusleiste zeigt
  den Geld-Behälter als Stat mit Fortschrittsbalken zur nächsten Stufe,
  Bottom-Navigation mit Icons und aktivem Zustand. Dashboard mit Stat-Karten,
  Skills/Aktionen mit Icons und umgebauten Karten.
- **Registrierungsfeld „Uni-Stadt" → „Heimatstadt"**: Das Feld, in dem
  Spieler ihre echte Herkunftsstadt angeben (reine Anzeige, keine
  Spielfunktion), heißt jetzt „Heimatstadt". Der alte Name kollidierte mit
  der fiktiven Spielwelt „Studistadt" (`editions`).

- **Karten-Abstand und Skill-Werte auf dem Dashboard**: Die Karten auf
  `/actions` und `/skills` haben mehr Luft (einheitlicher `space-y-8`-Abstand),
  und das Dashboard zeigt im Kartenblock „Dein Stand“ die aktuellen
  Skill-Stufen als Fortschrittsbalken statt reiner `1/20`-Zahl (Skillbaum-Seite
  ebenso).
- **Alpine.js und Live-Countdown für laufende Aktionen**: Die Restzeit einer
  offenen Schicht zählt auf `/actions` im Browser sekündlich runter (Alpine.js,
  vendored, kein Build-Schritt) und lädt beim Ablauf automatisch neu, damit der
  Server auszahlt. Der Meta-Refresh bleibt als No-JS-Fallback, der manuelle
  Neu-laden-Knopf ist dafür entfallen.
- **Werkstudenten-Job als zweite zeitbasierte Aktion**: Neben dem
  Flaschensammeln gibt es jetzt einen Job mit festem Stundenlohn (kein Glück,
  aber verlässlich). Die Auflösung läuft über einen `kind`-Dispatch
  (`collect`/`job`) mit gemeinsamem Buchungspfad für Geld, Laune, Ledger und
  Charity — Geld fließt weiterhin in denselben Behälter. Klausur/Studium folgt
  erst mit dem Skillsystem.
- **Behälter-Upgrade als erster Geld-Sink**: Der Behälter lässt sich auf dem
  Dashboard sofort aufrüsten (ein Tap, eine Transaktion; Ledger-Debit mit
  `reason='container_upgrade'`). Überlineare Kostenkurve `2000 × Level^1.8` Cent,
  Max-Stufe 4 (Bausparvertrag), danach blendet die UI den Knopf aus. Ohne diese
  Ausgabe-Möglichkeit war der Charity-Überlauf spannungslos.
- **Rebrand Pennergame → Studigame**: Go-Modul, alle Imports und der
  DB-Dateiname heißen jetzt `studigame`; Backup-Skript, docker-compose und
  IDE-Dateien nachgezogen
- **Bezirke durch Studienfächer ersetzt**: Die `districts`-Tabelle
  (Ertrags-/Risiko-Multiplikator) ist entfernt, `subjects` (Studienfach)
  eingeführt; die Charaktererstellung fragt jetzt das Studienfach ab statt
  einer Stadt. Bis das Skillsystem steht, ist das Studienfach rein Flavor
  (siehe `studigame-plan.md` §3b)
- **Spielwelt**: statt vier paralleler NRW-Editionen startet das Spiel mit
  einer fiktiven Uni-Stadt (**„Studistadt“**); die `editions`-Tabelle
  bleibt technisch für spätere Uni-Städte
- **Landingpage**: Teaser-Text neu formuliert – beschreibt das
  Studentenleben-Spiel auf eigene Faust statt als Pennergame-Hommage
- **Behälter-Überlauf**: Was nicht mehr in den Geld-Behälter passt, geht
  automatisch in den Spendentopf der Uni-Stadt statt zu verfallen
- **Dokumentation**: Plan, Roadmap und README auf den aktuellen Stand gebracht.
  Der Entwicklungsplan ist final aufs MVP geschnitten (siehe §3b) – klar gestaffelte
  Kernschleife: Sammeln + Behälter stehen, Behälter-Upgrade als erster Geld-Sink
  kommt als Nächstes, dann Balancing, dann scharf spielen.
  DaisyUI als bewusst verworfen gekennzeichnet, tote Plan-Verweise entfernt.
  Der Plan ist **implementierungsfertig**: alle MVP-Entscheidungen sind getroffen
  (Behälter-Upgrade als Geld-Sink: sofortiger Kauf, überlineare Kostenkurve
  `Basiswert × Level^1.8` mit Basiswert 2000 ct, Max-Stufe 4; Uni-Stadt
  „Studistadt“ und die 4 Studienfächer final; Kosten und Formeln in §3b).
  Offen bleiben nur Pre-Launch-Ops (Domain, VPS, Mailversand, Rechtliches) –
  die erledigt der Entwickler später beim Deploy

### Hinzugefügt

- Landingpage mit Teaser-Text und Warteliste (`GET /`, `POST /waitlist`),
  Absenden per htmx ohne Reload
- Registrierung, Login, Logout mit bcrypt-Passworthashes, Passwort-Reset und
  Double-Opt-In per E-Mail-Verifikation
- Session-Auth über httpOnly-Cookies mit serverseitiger Session-Tabelle
- CSRF-Schutz (Double-Submit-Cookie) auf allen POST-Routen; IP-Rate-Limiting
  auf Login, Registrierung und Passwort-Reset
- SQLite-Anbindung (WAL, Foreign Keys) mit eingebettetem Schema und
  Migrations-System (`internal/db/migrations`)
- Einheiten und Aktionen im Schema: `editions`, `subjects`, `characters`,
  `ledger`, `actions`
- Charaktererstellung unter `/character/new`: Studienfach wählen, Name setzen,
  10 € Startkapital; ein Charakter pro Edition, Name je Edition eindeutig
- Dashboard unter `/` mit Kasse, Laune und Studienfach des Charakters
- `internal/game`: reine Spielregeln für Sammelertrag, Behältergrößen und
  Charity-Überlauf, ohne Datenbank und ohne eigene Uhr
- Sammeln-Aktion unter `/actions`: Schichtlänge wählen (15 min bis 8 h), das
  Ergebnis wird erst beim Zurückkommen ausgewürfelt; eine Schicht pro Charakter,
  keine Doppelauszahlung
- Laufende Schicht zeigt Restzeit und Rückkehrzeit; die Seite lädt sich per
  Meta-Refresh genau einmal neu, wenn die Schicht fällig ist
- `Mailer`-Interface mit Konsolen- und SMTP-Implementierung (SMTP via Env-Vars)
- Deploy-Setup: Dockerfile, docker-compose, Caddy als TLS-Reverse-Proxy
- Unit-Tests für Auth, Rate-Limiter und die Spielregeln
- Structured Logging mit `log/slog`, Panik-Handling-Middleware,
  Security-Header, lokales htmx-Serving (CSP-kompatibel), `/healthz`,
  Session-Sweeper, Backup-Skript, CI/CD-Pipeline (`go vet`, `go test -race`)
- **Design-System**: Tailwind mit benutzerdefinierten Farben, mobile-first
  Layout mit Bottom-Navigation, Sticky-Statusleiste, wiederverwendbare
  Komponenten (button, card, form_field, flash, progress, statusbar, bottom_nav)

### Behoben

- **BAföG-Doppelauszahlung unter Last**: Zwei überlappende Requests mit
  demselben Zahlungszeiger konnten ein fälliges Intervall doppelt auszahlen.
  Die Auszahlung ist jetzt eine bedingte `UPDATE ... WHERE bafog_next_at = ?`
  — nur ein Request gewinnt, der zweite bucht nichts (mit Test belegt).
- **Weiterbildung starten bei DB-Fehler**: `StartSkillTraining` ignorierte den
  Fehler beim Nachholen fälliger Weiterbildungen; er wird jetzt weitergereicht,
  statt still einen fälligen Abschluss zu verschlucken.
- **Rate-Limit hinter Reverse-Proxy**: `ClientIP` liest jetzt `X-Forwarded-For`
  von Caddy. Vorher sahen alle Requests wie die Proxy-IP aus, wodurch das
  IP-Rate-Limit faktisch ein globales Limit für alle Spieler war statt eins pro
  IP. Zudem räumt der Limiter jetzt inaktive IP-Einträge auf (vorher wuchs
  seine Karte ohne Grenze).

- **Geldbetrag in der Statusleiste doppelt formatiert**: Die Sticky-Statusleiste
  zeigte im Kopf `€%!f(string=43)` statt des Betrags. Ursache: das Geld kommt
  bereits als formatierter String ins Template (`12,34 €`), die Komponente
  hat es aber noch einmal mit `%.2f` formatiert und dabei `%f` auf einen
  String angewendet. Jetzt wird der fertige Betrag unverändert angezeigt.

- **Live-Countdown brach unter CSP**: Die Content-Security-Policy
  (`script-src 'self'`) blockierte Alpine.js – es wertet `x-data`/`x-show`
  zur Laufzeit aus und braucht `'unsafe-eval'`; der Registrierungs-Code lag
  als Inline-Script. Beides gelöst: Komponente nach `static/js/actions.js`
  ausgelagert (`'self'`-Datei, keine Inline-Skripte) und `script-src` um
  `'unsafe-eval'` ergänzt.

- Dockerfile auf Go 1.27 (D1)
- CSRF + Rate-Limit auf `POST /waitlist` (D3)
- Sessions beim Passwort-Reset invalidieren (D4)
- `Register` nur UNIQUE-Verletzung als „E-Mail vergeben“ werten (D5)
- Migrations-System (D11)
- Tailwind-Build lud `tailwind.config.js` nie (fehlende `@config`-Direktive),
  dadurch waren Custom-Farben und Komponentenklassen nicht im CSS – Seiten
  liefen unstyled aus
- Fehlender Logout-Button in der UI; doppelt gerenderte Flash-Meldung auf
  Login/Register/Reset
- Docker-Build schlug fehl, weil das mitgelieferte `tailwindcss`-Binary nur auf
  macOS lief; Build und `make css` laden jetzt die passende Version selbst
- Überschriften/Fließtext nutzten Schrift-Klassen, die es im CSS nicht gab
- Nach dem Passwort-Reset führt ein normaler Link zum Login statt Inline-JS;
  die Content-Security-Policy erlaubt keine Inline-Skripte mehr
