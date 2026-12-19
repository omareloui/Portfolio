# My Portfolio

[![Commitizen friendly](https://img.shields.io/badge/commitizen-friendly-brightgreen.svg)](http://commitizen.github.io/cz-cli/)

![Header image](./web/public/images/heading.webp)

My portfolio website: a single Go binary rendering [templ](https://templ.guide) templates, with content in SQLite and a small admin to edit it.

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

Use a different admin password with `make env ADMIN_PASS='something long'`, or hash one yourself with `echo 'pw' | make hashpw`.

## Commands

| Command       | What it does                                            |
| ------------- | ------------------------------------------------------- |
| `make dev`    | Live reload with air                                    |
| `make run`    | Build and run once                                      |
| `make build`  | Regenerate code/assets and build `bin/portfolio`        |
| `make test`   | Tests with the race detector                            |
| `make docker` | Build the container image                               |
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
internal/db        schema, seed, queries (sqlc)
internal/content   loads the DB into an in-memory snapshot
internal/view      templ pages and components
internal/server    routes, page cache, guestbook, resume proxy
internal/admin     content editor
internal/assets    embedded, precompressed static files
web/               CSS, TypeScript and public files
tools/assets       esbuild bundler
```

---

## License

MIT.
