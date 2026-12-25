# My Portfolio

My portfolio website: a single Go binary rendering [templ](https://templ.guide) templates, with content in SQLite and a small admin to edit it.

- Pixel bento layout with GSAP animations (vendored, no CDN)
- English, Spanish and Egyptian Arabic (RTL), served under `/`, `/es` and `/ar`
- Home, personal page, guestbook and privacy notice; `/resume` (or `/cv`) proxies the resume PDF
- Admin at `/admin`: edit content and translations, upload images, toggle languages, the personal page and any tile or single row (project, job, shelf item…), refetch the resume, and download or import the SQLite database
- First-party analytics in the same database (no Google Analytics), shown at `/admin/analytics`

## Requirements

- Go 1.27+
- [templ](https://templ.guide) and [sqlc](https://sqlc.dev) (only to regenerate code; the generated Go is committed)
- [air](https://github.com/air-verse/air) (optional, for live reload)

No Node: CSS and TypeScript are bundled by esbuild's Go API (`tools/assets`).

## Setup

```bash
git clone git@github.com:omareloui/portfolio.git
cd portfolio

make env   # writes .env with a temp admin password (12345678) and a random session key
make dev   # live reload on http://127.0.0.1:8080
```

The database is created and seeded on first run. Edit content at `/admin`.

English lives in the plain DB columns and is the fallback; translations live in sibling `<col>_es` / `<col>_ar` columns.

Use a different admin password with `make env ADMIN_PASS='something long'`, or hash one yourself with `echo 'pw' | make hashpw`.

## Commands

| Command       | What it does                                              |
| ------------- | --------------------------------------------------------- |
| `make dev`    | Live reload with air                                      |
| `make run`    | Build and run once                                        |
| `make build`  | Regenerate code/assets and build `bin/portfolio`          |
| `make test`   | Tests with the race detector                              |
| `make docker` | Build the container image                                 |
| `make check`  | `go vet` + tests                                          |
| `make fmt`    | Format Go and templ sources                               |
| `make logo`   | Render the pixel logo into the nav, favicon and PWA icons |
| `make clean`  | Remove build output, generated assets and the local DB    |

## Configuration

| Variable              | Default        | Notes                                        |
| --------------------- | -------------- | -------------------------------------------- |
| `ADDR`                | `:8080`        | Listen address                               |
| `DB_PATH`             | `portfolio.db` | SQLite file (`/data/portfolio.db` in Docker) |
| `UPLOADS_DIR`         | next to DB     | Admin image uploads, served at `/uploads/`   |
| `ADMIN_PASSWORD_HASH` |                | Enables `/admin` (argon2id from `hashpw`)    |
| `SESSION_KEY`         | random         | ≥ 32 chars; signs admin cookies              |
| `TRUST_PROXY`         | off            | Use `X-Forwarded-For` for client IPs         |
| `SECURE_COOKIES`      | off            | Set when served over HTTPS                   |
| `LOG_LEVEL`           | `info`         | `debug`, `info`, `warn`, `error`             |
| `GEOIP`               | on             | `off` skips the IP geolocation download      |
| `MAIL_FROM`           |                | SES sender; unset logs emails instead        |

Images uploaded from the admin are stored in `UPLOADS_DIR` (`/data/uploads` in Docker, on the same volume as the database). The admin's Backup page downloads both as one `.zip` (`portfolio.db` plus `uploads/<sub>/<file>`); importing that `.zip` there restores the database and adds the images. Older `.db` files and images-only `.zip` backups still import. The same page lists the database copies kept next to `DB_PATH` (`portfolio.db.<reason>-<time>.db`, made before every import or switch, or with *Save a copy now*) and can download, delete, or switch the live database to any of them; switching saves the current database first.

## Analytics

The page script sends a pageview beacon (`POST /a/e`) on load and one per outbound link click; resume downloads and guestbook signs and hearts are recorded server-side. Bots, signed-in admin visits and browsers sending Global Privacy Control (`Sec-GPC: 1`) or Do Not Track (`DNT: 1`) are skipped; `/privacy` explains all this to visitors. A cookie banner asks before the first-party `vid` cookie (new vs returning visitors) is set: until a choice is made, pageviews are counted anonymously; after "Decline" nothing is recorded and `vid` is cleared (`POST /a/forget`).

Raw IPs are never stored: they are resolved to a country and city with the free [DB-IP City Lite](https://db-ip.com/db/lite.php) database (CC BY 4.0), downloaded into `geo/` next to the database on first start and refreshed monthly. Raw hits are kept for 90 days; daily rollups (`hits_daily`) are kept forever and back the longer ranges in the admin.

---

## License

MIT.
