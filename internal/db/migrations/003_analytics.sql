-- Schema v3: first-party analytics (replaces Google Analytics).
-- `hits` keeps one row per tracked interaction for 90 days; `hits_daily`
-- keeps per-day rollups forever. Raw IPs are never stored: only the country
-- and city they resolve to. Days are UTC.

CREATE TABLE hits (
  id       INTEGER PRIMARY KEY,
  ts       INTEGER NOT NULL, -- unix seconds
  kind     TEXT    NOT NULL CHECK (kind IN ('pageview', 'resume', 'outbound', 'sign', 'heart')),
  path     TEXT    NOT NULL DEFAULT '', -- page path without the language prefix
  lang     TEXT    NOT NULL DEFAULT '',
  target   TEXT    NOT NULL DEFAULT '', -- outbound URL
  referrer TEXT    NOT NULL DEFAULT '', -- external referrer host
  visitor  TEXT    NOT NULL DEFAULT '', -- first-party cookie id
  new      INTEGER NOT NULL DEFAULT 0,  -- 1 on a visitor's first hit
  country  TEXT    NOT NULL DEFAULT '', -- ISO 3166-1 alpha-2
  city     TEXT    NOT NULL DEFAULT '',
  device   TEXT    NOT NULL DEFAULT '',
  browser  TEXT    NOT NULL DEFAULT '',
  os       TEXT    NOT NULL DEFAULT ''
);

CREATE INDEX hits_ts ON hits (ts);
CREATE INDEX hits_kind_ts ON hits (kind, ts);

-- metric is 'total' (key = kind) or a pageview dimension (path, referrer,
-- country, city, device, browser, os, lang) or 'outbound' (key = target).
CREATE TABLE hits_daily (
  day      TEXT    NOT NULL, -- YYYY-MM-DD
  metric   TEXT    NOT NULL,
  key      TEXT    NOT NULL,
  hits     INTEGER NOT NULL DEFAULT 0,
  visitors INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (day, metric, key)
) WITHOUT ROWID;
