-- Schema v2: photos on hobbies, and the personal page's shelf of favourite
-- movies, games and books.

ALTER TABLE hobbies ADD COLUMN images TEXT NOT NULL DEFAULT '';

CREATE TABLE favorites (
  id       INTEGER PRIMARY KEY,
  pos      INTEGER NOT NULL DEFAULT 0,
  kind     TEXT    NOT NULL CHECK (kind IN ('movie', 'game', 'book')),
  title    TEXT    NOT NULL,
  title_es TEXT    NOT NULL DEFAULT '',
  title_ar TEXT    NOT NULL DEFAULT '',
  creator  TEXT    NOT NULL DEFAULT '',
  year     TEXT    NOT NULL DEFAULT '',
  note     TEXT    NOT NULL DEFAULT '',
  note_es  TEXT    NOT NULL DEFAULT '',
  note_ar  TEXT    NOT NULL DEFAULT '',
  cover    TEXT    NOT NULL DEFAULT ''
);
