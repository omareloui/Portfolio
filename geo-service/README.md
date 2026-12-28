# geo-service

IP address to location, as a small service the portfolio and links can share.
Written in [Blood](https://github.com/anomalyco/blood) 0.0.25, which is pre-alpha.

**First version: nothing here has been compiled or run yet.**

```sh
docker build -t geo geo-service         # installs Blood, runs the tests, builds
docker run --rm --network host -v geo-data:/data geo
curl 'http://127.0.0.1:8090/lookup?ip=8.8.8.8'
```

`--network host` is for Linux. The first start downloads the database (about
125 MB unpacked), so give it a moment.

| Request | Answer |
| --- | --- |
| `GET /lookup?ip=<v4 or v6>` | `200` `{"country","city","latitude","longitude"}` |
| unknown or non-public address | `404` |
| missing or bad address | `400` |
| no database yet | `503` |
| `GET /health` | `200` |

It listens on `127.0.0.1` only. The apps on the pantheon host share its network,
so they can reach it and the internet cannot. That also keeps Blood's unaudited
TLS out of it: the service speaks plain HTTP, and `curl` does the download.

Location data: [IP geolocation by DB-IP](https://db-ip.com), CC BY 4.0. Show that
credit wherever the data is shown.

## Files

| File | What it holds |
| --- | --- |
| `mmdb.blood` | reads the MaxMind DB format: search tree, then typed values |
| `server.blood` | routes, handlers, `main` |
| `geo_tests.blood` | a hand-built tiny database and the tests |
| `run.sh` | downloads the database and refreshes it, then starts the server |
| `package.blood` | the one dependency, `http`, and what it may access |

## Reading the Blood

- **No imports.** `namespace geo` joins the three files; anything else is named in
  full (`std.sys.Fs`, `http.Response`).
- **`needs` and `fails`** are part of a signature: what a function may touch and
  how it can fail. `lookup` needs nothing, so it cannot read a file or a clock.
  `?` passes a failure up, `??` replaces it with a default, `try/catch` must cover
  every failure.
- **Services and layers.** `http.App` is an interface and `layer App.Geo` is one
  implementation. `provide { ... }` picks what stands behind a `needs`, which is
  how the tests swap the real filesystem for `std.sys.MemFs()`.
- **Ownership without a garbage collector.** `std.ReadMap` is `linear`: it must be
  closed exactly once, hence the `defer`. `[u8]` is a borrowed view into it, and
  `move` hands a value over.
- **Traps.** Overflow or an index out of range in a handler stops the whole
  server. That is why `mmdb.blood` checks bounds and fails with `Corrupt` first.
  A container restart policy covers what is left.

## Not done

- The portfolio and links still do their own lookups.
- No deploy: it needs a task definition, an ECR repo, a data folder and an arm64
  build.
