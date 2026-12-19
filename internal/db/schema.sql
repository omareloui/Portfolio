-- Schema v1. Applied by open.go when PRAGMA user_version < 1; later changes
-- live in migrations/ and are applied in order after it.
-- Text columns are NOT NULL DEFAULT '' so the generated Go types are plain strings.
-- List-ish fields (bullets, tech, images, items) hold one item per line.
-- `pos` orders rows on the page (ascending), editable in the admin.
-- i18n: the plain column is English; <col>_es / <col>_ar hold the Spanish and
-- Egyptian Arabic versions. An empty translation falls back to English.
-- Month columns (from_date, to_date) are 'YYYY-MM', formatted per language.

CREATE TABLE settings (
  key      TEXT PRIMARY KEY,
  value    TEXT NOT NULL DEFAULT '',
  value_es TEXT NOT NULL DEFAULT '',
  value_ar TEXT NOT NULL DEFAULT ''
) WITHOUT ROWID;

-- Site copy (nav, headings, page titles…). Keys and their built-in defaults
-- live in internal/i18n/text.go and are inserted on startup if missing.
CREATE TABLE ui_text (
  key      TEXT PRIMARY KEY,
  value    TEXT NOT NULL DEFAULT '',
  value_es TEXT NOT NULL DEFAULT '',
  value_ar TEXT NOT NULL DEFAULT ''
) WITHOUT ROWID;

CREATE TABLE socials (
  id    INTEGER PRIMARY KEY,
  pos   INTEGER NOT NULL DEFAULT 0,
  slug  TEXT    NOT NULL,
  label TEXT    NOT NULL
);

CREATE TABLE now_lines (
  id            INTEGER PRIMARY KEY,
  pos           INTEGER NOT NULL DEFAULT 0,
  text          TEXT    NOT NULL,
  text_es       TEXT    NOT NULL DEFAULT '',
  text_ar       TEXT    NOT NULL DEFAULT '',
  link_label    TEXT    NOT NULL DEFAULT '',
  link_label_es TEXT    NOT NULL DEFAULT '',
  link_label_ar TEXT    NOT NULL DEFAULT '',
  link_href     TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE work (
  id         INTEGER PRIMARY KEY,
  pos        INTEGER NOT NULL DEFAULT 0,
  from_date  TEXT    NOT NULL,
  to_date    TEXT    NOT NULL DEFAULT '',
  title      TEXT    NOT NULL,
  title_es   TEXT    NOT NULL DEFAULT '',
  title_ar   TEXT    NOT NULL DEFAULT '',
  company    TEXT    NOT NULL,
  link       TEXT    NOT NULL DEFAULT '',
  bullets    TEXT    NOT NULL DEFAULT '',
  bullets_es TEXT    NOT NULL DEFAULT '',
  bullets_ar TEXT    NOT NULL DEFAULT '',
  tech       TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE projects (
  id             INTEGER PRIMARY KEY,
  pos            INTEGER NOT NULL DEFAULT 0,
  title          TEXT    NOT NULL,
  subtitle       TEXT    NOT NULL DEFAULT '',
  subtitle_es    TEXT    NOT NULL DEFAULT '',
  subtitle_ar    TEXT    NOT NULL DEFAULT '',
  description    TEXT    NOT NULL DEFAULT '',
  description_es TEXT    NOT NULL DEFAULT '',
  description_ar TEXT    NOT NULL DEFAULT '',
  tone           TEXT    NOT NULL DEFAULT '#e8643c',
  link           TEXT    NOT NULL DEFAULT '',
  github         TEXT    NOT NULL DEFAULT '',
  images         TEXT    NOT NULL DEFAULT '',
  technologies   TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE tech_groups (
  id       INTEGER PRIMARY KEY,
  pos      INTEGER NOT NULL DEFAULT 0,
  slug     TEXT    NOT NULL UNIQUE,
  title    TEXT    NOT NULL,
  title_es TEXT    NOT NULL DEFAULT '',
  title_ar TEXT    NOT NULL DEFAULT '',
  blurb    TEXT    NOT NULL DEFAULT '',
  blurb_es TEXT    NOT NULL DEFAULT '',
  blurb_ar TEXT    NOT NULL DEFAULT '',
  items    TEXT    NOT NULL DEFAULT '',
  visible  INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE greetings (
  id   INTEGER PRIMARY KEY,
  pos  INTEGER NOT NULL DEFAULT 0,
  text TEXT    NOT NULL
);

CREATE TABLE hobbies (
  id            INTEGER PRIMARY KEY,
  pos           INTEGER NOT NULL DEFAULT 0,
  title         TEXT    NOT NULL,
  title_es      TEXT    NOT NULL DEFAULT '',
  title_ar      TEXT    NOT NULL DEFAULT '',
  body          TEXT    NOT NULL DEFAULT '',
  body_es       TEXT    NOT NULL DEFAULT '',
  body_ar       TEXT    NOT NULL DEFAULT '',
  tone          TEXT    NOT NULL DEFAULT '#e8643c',
  link_label    TEXT    NOT NULL DEFAULT '',
  link_label_es TEXT    NOT NULL DEFAULT '',
  link_label_ar TEXT    NOT NULL DEFAULT '',
  link_href     TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE languages (
  id       INTEGER PRIMARY KEY,
  pos      INTEGER NOT NULL DEFAULT 0,
  name     TEXT    NOT NULL,
  name_es  TEXT    NOT NULL DEFAULT '',
  name_ar  TEXT    NOT NULL DEFAULT '',
  level    TEXT    NOT NULL DEFAULT '',
  level_es TEXT    NOT NULL DEFAULT '',
  level_ar TEXT    NOT NULL DEFAULT '',
  pct      INTEGER NOT NULL DEFAULT 0 CHECK (pct BETWEEN 0 AND 100)
);

CREATE TABLE setup (
  id    INTEGER PRIMARY KEY,
  pos   INTEGER NOT NULL DEFAULT 0,
  key   TEXT    NOT NULL,
  value TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE routine (
  id      INTEGER PRIMARY KEY,
  pos     INTEGER NOT NULL DEFAULT 0,
  time    TEXT    NOT NULL,
  what    TEXT    NOT NULL,
  what_es TEXT    NOT NULL DEFAULT '',
  what_ar TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE plans (
  id      INTEGER PRIMARY KEY,
  pos     INTEGER NOT NULL DEFAULT 0,
  what    TEXT    NOT NULL,
  what_es TEXT    NOT NULL DEFAULT '',
  what_ar TEXT    NOT NULL DEFAULT '',
  status  TEXT    NOT NULL DEFAULT 'planned' CHECK (status IN ('done', 'ongoing', 'planned'))
);

CREATE TABLE counters (
  id       INTEGER PRIMARY KEY,
  pos      INTEGER NOT NULL DEFAULT 0,
  value    INTEGER NOT NULL DEFAULT 0,
  label    TEXT    NOT NULL,
  label_es TEXT    NOT NULL DEFAULT '',
  label_ar TEXT    NOT NULL DEFAULT '',
  raw      INTEGER NOT NULL DEFAULT 0,
  suffix   TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE quotes (
  id     INTEGER PRIMARY KEY,
  text   TEXT    NOT NULL,
  author TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE guestbook (
  id            INTEGER PRIMARY KEY,
  name          TEXT    NOT NULL,
  message       TEXT    NOT NULL,
  tone          TEXT    NOT NULL,
  created_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
  hearts        INTEGER NOT NULL DEFAULT 0,
  owner_hearted INTEGER NOT NULL DEFAULT 0,
  hidden        INTEGER NOT NULL DEFAULT 0,
  ip_hash       TEXT    NOT NULL DEFAULT ''
);

CREATE INDEX guestbook_visible ON guestbook (hidden, id DESC);

CREATE TABLE hearts (
  entry_id INTEGER NOT NULL REFERENCES guestbook (id) ON DELETE CASCADE,
  voter    TEXT    NOT NULL,
  PRIMARY KEY (entry_id, voter)
) WITHOUT ROWID;
