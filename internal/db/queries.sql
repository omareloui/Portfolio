-- Read queries for the content snapshot, plus guestbook writes.
-- Admin CRUD is metadata-driven (see internal/admin/resources.go).

-- name: ListSettings :many
SELECT * FROM settings;

-- name: ListSocials :many
SELECT * FROM socials ORDER BY pos, id;

-- name: ListNowLines :many
SELECT * FROM now_lines ORDER BY pos, id;

-- name: ListWork :many
SELECT * FROM work ORDER BY pos, id;

-- name: ListProjects :many
SELECT * FROM projects ORDER BY pos, id;

-- name: ListTechGroups :many
SELECT * FROM tech_groups ORDER BY pos, id;

-- name: ListGreetings :many
SELECT * FROM greetings ORDER BY pos, id;

-- name: ListHobbies :many
SELECT * FROM hobbies ORDER BY pos, id;

-- name: ListFavorites :many
SELECT * FROM favorites ORDER BY kind, pos, id;

-- name: ListLanguages :many
SELECT * FROM languages ORDER BY pos, id;

-- name: ListSetup :many
SELECT * FROM setup ORDER BY pos, id;

-- name: ListRoutine :many
SELECT * FROM routine ORDER BY pos, id;

-- name: ListPlans :many
SELECT * FROM plans ORDER BY pos, id;

-- name: ListCounters :many
SELECT * FROM counters ORDER BY pos, id;

-- name: CountQuotes :one
SELECT count(*) FROM quotes;

-- name: QuoteAt :one
SELECT text, author FROM quotes ORDER BY id LIMIT 1 OFFSET ?;

-- name: InsertQuote :exec
INSERT INTO quotes (text, author) VALUES (?, ?);

-- name: ListGuestbook :many
SELECT id, name, message, tone, created_at, hearts, owner_hearted
FROM guestbook
WHERE hidden = 0
ORDER BY id DESC
LIMIT 500;

-- name: InsertGuestbook :one
INSERT INTO guestbook (name, message, tone, ip_hash)
VALUES (?, ?, ?, ?)
RETURNING id;

-- name: GuestbookExists :one
SELECT count(*) FROM guestbook WHERE id = ? AND hidden = 0;

-- name: InsertHeart :execrows
INSERT OR IGNORE INTO hearts (entry_id, voter) VALUES (?, ?);

-- name: DeleteHeart :execrows
DELETE FROM hearts WHERE entry_id = ? AND voter = ?;

-- name: SyncHearts :one
-- hearts is a cache of count(hearts); recount instead of +/-1 so it can't drift.
UPDATE guestbook SET hearts = (SELECT count(*) FROM hearts WHERE entry_id = guestbook.id) WHERE id = ? RETURNING hearts;

-- name: SetOwnerHeart :exec
UPDATE guestbook SET owner_hearted = ? WHERE id = ?;

-- name: ListVoterHearts :many
SELECT entry_id FROM hearts WHERE voter = ?;

-- name: ListHeartState :many
SELECT id, hearts, owner_hearted FROM guestbook WHERE hidden = 0;

-- name: GetHeartState :one
SELECT hearts, owner_hearted FROM guestbook WHERE id = ? AND hidden = 0;

-- name: RecentGuestbookByIP :one
SELECT count(*) FROM guestbook WHERE ip_hash = ? AND created_at > ?;

-- name: ListUIText :many
SELECT * FROM ui_text;

-- name: EnsureUIText :exec
INSERT OR IGNORE INTO ui_text (key, value, value_es, value_ar) VALUES (?, ?, ?, ?);

-- name: InsertHit :exec
INSERT INTO hits (ts, kind, path, lang, target, referrer, visitor, new, country, city, device, browser, os)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: PurgeHits :execrows
DELETE FROM hits WHERE ts < ?;

-- name: LastRolledDay :one
SELECT CAST(coalesce(max(day), '') AS TEXT) FROM hits_daily;

-- name: FirstHitTS :one
SELECT CAST(coalesce(min(ts), 0) AS INTEGER) FROM hits;
