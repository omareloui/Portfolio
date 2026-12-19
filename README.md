# My Portfolio

My portfolio website: a single Go binary rendering [templ](https://templ.guide) templates, with content in SQLite and a small admin to edit it.

- Pixel bento layout with GSAP animations (vendored, no CDN)
- English, Spanish and Egyptian Arabic (RTL), served under `/`, `/es` and `/ar`
- Home, personal page and guestbook; `/resume` (or `/cv`) proxies the resume PDF
- Admin at `/admin`: edit content and translations, upload images, toggle languages and the personal page, refetch the resume, and download or import the SQLite database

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

Images uploaded from the admin are stored in `UPLOADS_DIR` (`/data/uploads` in Docker, on the same volume as the database). The `.db` download doesn't include them: download them separately as a `.zip` from the admin dashboard, and import that `.zip` there to restore them.

---

## License

MIT.
