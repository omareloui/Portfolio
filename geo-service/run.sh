#!/bin/sh
# Keeps DB-IP's free city database fresh and runs the service.
set -u
db=${GEO_DB:-/data/dbip-city-lite.mmdb}

fetch() {
    # DB-IP publishes a new edition each month: keep the file for 35 days.
    [ -n "$(find "$db" -mtime -35 2>/dev/null)" ] && return 0
    this=$(date -u +%Y-%m)
    # This month's edition may not be out yet.
    last=$(date -u -d "$this-01 -1 day" +%Y-%m)
    for month in "$this" "$last"; do
        url="https://download.db-ip.com/free/dbip-city-lite-$month.mmdb.gz"
        if curl -fsSL -o "$db.gz" "$url" && gunzip -c "$db.gz" >"$db.tmp"; then
            # Rename is atomic, so a lookup never sees half a file.
            mv "$db.tmp" "$db"
            rm -f "$db.gz"
            return 0
        fi
    done
    rm -f "$db.gz" "$db.tmp"
    return 1
}

fetch || echo "geo: no database yet" >&2
while sleep 86400; do
    fetch || echo "geo: database refresh failed" >&2
done &
exec geo
