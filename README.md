# My Portfolio

My portfolio website: a single Go binary rendering [templ](https://templ.guide) templates, with content in SQLite and a small admin to edit it.

- Pixel bento layout with GSAP animations (vendored, no CDN)
- English, Spanish and Egyptian Arabic (RTL), served under `/`, `/es` and `/ar`
- Home, personal page and guestbook; `/resume` (or `/cv`) proxies the resume PDF
- Admin at `/admin`: edit content and translations, toggle languages and the personal page, refetch the resume, and download or import the SQLite database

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

| Command       | What it does                                            |
| ------------- | ------------------------------------------------------- |
| `make dev`    | Live reload with air                                    |
| `make run`    | Build and run once                                      |
| `make build`  | Regenerate code/assets and build `bin/portfolio`        |
| `make test`   | Tests with the race detector                            |
| `make docker` | Build the container image                               |
| `make check`  | `go vet` + tests                                        |
| `make fmt`    | Format Go and templ sources                             |
| `make logo`   | Render the pixel logo into the nav, favicon and PWA icons |
| `make clean`  | Remove build output, generated assets and the local DB  |

## Configuration

| Variable              | Default         | Notes                                              |
| --------------------- | --------------- | -------------------------------------------------- |
| `ADDR`                | `:8080`         | Listen address                                     |
| `DB_PATH`             | `portfolio.db`  | SQLite file (`/data/portfolio.db` in Docker)       |
| `ADMIN_PASSWORD_HASH` |                 | Enables `/admin` (argon2id from `hashpw`)          |
| `SESSION_KEY`         | random          | ≥ 32 chars; signs admin cookies                    |
| `TRUST_PROXY`         | off             | Use `X-Forwarded-For` for client IPs               |
| `SECURE_COOKIES`      | off             | Set when served over HTTPS                         |
| `LOG_LEVEL`           | `info`          | `debug`, `info`, `warn`, `error`                   |

## Layout

```
cmd/portfolio      entrypoint (server + `hashpw`)
internal/auth      admin password hashing and sessions
internal/db        schema, seed, queries (sqlc)
internal/i18n      languages and translation helpers
internal/content   loads the DB into an in-memory snapshot
internal/view      templ pages and components
internal/server    routes, page cache, guestbook, resume proxy
internal/admin     content editor
internal/assets    embedded, precompressed static files
web/               CSS, TypeScript, vendored JS and public files
tools/assets       esbuild bundler
tools/logo         pixel logo renderer
```

## Deploy

`omareloui.com` runs on the shared pantheon AWS host. Pushing to `main` builds the image and deploys it; setup and runbooks are in [`aws/README.md`](aws/README.md). `/health` reports the served commit.

---

## License

MIT.
