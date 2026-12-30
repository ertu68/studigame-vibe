-- v1 beta: degrees, flat shares (WG), messages, duels, event log, moderation.

CREATE TABLE wgs (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    edition_id  INTEGER NOT NULL REFERENCES editions(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    founder_id  INTEGER REFERENCES characters(id) ON DELETE SET NULL,
    open        BOOLEAN NOT NULL DEFAULT TRUE,   -- anyone may move in
    cash_cents  INTEGER NOT NULL DEFAULT 0 CHECK (cash_cents >= 0),
    router      INTEGER NOT NULL DEFAULT 0,
    shelf       INTEGER NOT NULL DEFAULT 0,
    coffee      INTEGER NOT NULL DEFAULT 0,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(edition_id, name)
);

ALTER TABLE characters ADD COLUMN degrees INTEGER NOT NULL DEFAULT 0;
ALTER TABLE characters ADD COLUMN donated_cents INTEGER NOT NULL DEFAULT 0;
ALTER TABLE characters ADD COLUMN wg_id INTEGER NULL REFERENCES wgs(id) ON DELETE SET NULL;
ALTER TABLE characters ADD COLUMN wg_joined_at DATETIME NULL;
CREATE INDEX idx_characters_wg ON characters(wg_id);
DROP INDEX idx_characters_ects;
CREATE INDEX idx_characters_rank ON characters(edition_id, degrees DESC, ects_cents DESC);

-- Exactly one of recipient_id (private message) and wg_id (WG board) is set.
CREATE TABLE messages (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    sender_id    INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    recipient_id INTEGER NULL REFERENCES characters(id) ON DELETE CASCADE,
    wg_id        INTEGER NULL REFERENCES wgs(id) ON DELETE CASCADE,
    body         TEXT NOT NULL,
    read         BOOLEAN NOT NULL DEFAULT FALSE,
    created_at   DATETIME NOT NULL,
    CHECK ((recipient_id IS NULL) <> (wg_id IS NULL))
);
CREATE INDEX idx_messages_recipient ON messages(recipient_id, id DESC);
CREATE INDEX idx_messages_wg ON messages(wg_id, id DESC);

CREATE TABLE blocks (
    character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    blocked_id   INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    PRIMARY KEY (character_id, blocked_id)
);

-- body is a copy, so a report survives the deletion of the message.
CREATE TABLE reports (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    reporter_id INTEGER NULL REFERENCES characters(id) ON DELETE SET NULL,
    target_id   INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    body        TEXT NOT NULL,
    created_at  DATETIME NOT NULL
);

CREATE TABLE duels (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    challenger_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    defender_id   INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    won           BOOLEAN NOT NULL,              -- from the challenger's side
    stake_cents   INTEGER NOT NULL,
    created_at    DATETIME NOT NULL
);
CREATE INDEX idx_duels_defender ON duels(defender_id, created_at);
CREATE INDEX idx_duels_challenger ON duels(challenger_id, created_at);

-- What happened to a character. Unseen rows are shown once on the next page.
CREATE TABLE events (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    title        TEXT NOT NULL,
    detail       TEXT NOT NULL,
    seen         BOOLEAN NOT NULL DEFAULT FALSE,
    created_at   DATETIME NOT NULL
);
CREATE INDEX idx_events_character ON events(character_id, id DESC);

ALTER TABLE users ADD COLUMN banned BOOLEAN NOT NULL DEFAULT FALSE;

-- Registration is open, the waitlist has no purpose anymore.
DROP TABLE waitlist;

INSERT INTO shop_items (id, name, description, price_cents, category, effect_type, effect_value, max_quantity) VALUES
(9,  'Bibliotheksausweis', 'Zutritt auch nach 22 Uhr', 4000, 'equipment', 'study_bonus', 5, 1),
(10, 'Schreibtischstuhl', 'Vom Sperrmüll, aber mit Lordosenstütze', 12000, 'equipment', 'mood_bonus', 10, 1),
(11, 'Zweiter Monitor', 'Links das Skript, rechts die Serie', 22000, 'equipment', 'study_bonus', 10, 1),
(12, 'Saxophon', 'Die Nachbarn kennen jetzt deinen Namen', 18000, 'instrument', 'passive_income', 150, 1),
(13, 'Altbauwohnung', 'Stuck, Dielen, Durchlauferhitzer', 150000, 'housing', 'container_bonus', 80000, 1),
(14, 'Eigentumswohnung', 'Deine Eltern erzählen allen davon', 400000, 'housing', 'container_bonus', 200000, 1);
UPDATE shop_items SET description = 'Zehn Prozent auf alles, was du nicht brauchst' WHERE id = 1;
UPDATE shop_items SET description = 'Fünf Jahre alt, Akku hält eine halbe Vorlesung' WHERE id = 2;
UPDATE shop_items SET description = 'Bremse geht, Licht nicht. Mit Korb.' WHERE id = 3;
UPDATE shop_items SET description = 'Drei Akkorde reichen für die Fußgängerzone' WHERE id = 4;
UPDATE shop_items SET description = 'Mit Demo-Song. Der Demo-Song bringt am meisten.' WHERE id = 5;
UPDATE shop_items SET description = '11 Quadratmeter, Blick auf die Mülltonnen' WHERE id = 6;
UPDATE shop_items SET description = 'Eigenes Bad, geteilte Küche, geteilter Käse' WHERE id = 7;
UPDATE shop_items SET description = 'Die Waschmaschine steht in der Küche. Alles steht in der Küche.' WHERE id = 8;

-- "Tessa" and "tessa" must not be two people. The older one keeps the name.
UPDATE characters SET name = name || ' ' || id WHERE EXISTS (
    SELECT 1 FROM characters o
    WHERE o.edition_id = characters.edition_id AND o.name = characters.name COLLATE NOCASE AND o.id < characters.id
);
CREATE UNIQUE INDEX idx_characters_name ON characters(edition_id, name COLLATE NOCASE);
CREATE UNIQUE INDEX idx_wgs_name ON wgs(edition_id, name COLLATE NOCASE);
