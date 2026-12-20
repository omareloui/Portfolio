// Package geo resolves IP addresses to a country and city with the free
// DB-IP "IP to City Lite" database (CC BY 4.0, https://db-ip.com). The
// database is downloaded into a directory on first start and refreshed
// monthly; it is memory-mapped, so it stays off the Go heap, and on Linux
// the mapping is marked random-access so only the pages lookups touch stay
// resident.
//
// Every failure is soft: without a database, lookups return empty strings.
package geo

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/oschwald/maxminddb-golang/v2"
)

const (
	fileName = "dbip-city-lite.mmdb"
	// DB-IP publishes a new edition at the start of every month.
	maxAge = 35 * 24 * time.Hour
	// The gzipped city edition is ~130 MB unpacked; cap a runaway download.
	maxSize = 512 << 20
)

// Attribution is the credit the DB-IP licence asks for wherever the data is
// shown.
const (
	AttributionText = "IP geolocation by DB-IP"
	AttributionURL  = "https://db-ip.com"
)

// DB is safe for concurrent use. The zero value (and nil) look up nothing.
type DB struct {
	dir    string
	client *http.Client
	// urlFor builds the download URL for a month (swapped in tests).
	urlFor func(time.Time) string

	mu sync.RWMutex
	r  *reader
}

// reader is a maxminddb.Reader over a mapping that openReader may own.
type reader struct {
	*maxminddb.Reader
	unmap func() error
}

func (r *reader) Close() error {
	err := r.Reader.Close()
	if r.unmap != nil {
		if uerr := r.unmap(); err == nil {
			err = uerr
		}
	}
	return err
}

// Open uses dir for the database file, opening it when already present.
// Call Loop to download and refresh it.
func Open(dir string) *DB {
	d := &DB{
		dir:    dir,
		client: &http.Client{Timeout: 5 * time.Minute},
		urlFor: func(t time.Time) string {
			return "https://download.db-ip.com/free/dbip-city-lite-" + t.Format("2006-01") + ".mmdb.gz"
		},
	}
	if err := d.open(); err != nil && !os.IsNotExist(err) {
		slog.Warn("geo: open database", "err", err)
	}
	return d
}

func (d *DB) path() string { return filepath.Join(d.dir, fileName) }

func (d *DB) open() error {
	r, err := openReader(d.path())
	if err != nil {
		return err
	}
	d.mu.Lock()
	old := d.r
	d.r = r
	d.mu.Unlock()
	if old != nil {
		old.Close()
	}
	return nil
}

// Close releases the database.
func (d *DB) Close() error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.r == nil {
		return nil
	}
	err := d.r.Close()
	d.r = nil
	return err
}

type record struct {
	Country struct {
		ISOCode string `maxminddb:"iso_code"`
	} `maxminddb:"country"`
	City struct {
		Names struct {
			EN string `maxminddb:"en"`
		} `maxminddb:"names"`
	} `maxminddb:"city"`
}

// Lookup returns the ISO country code and English city name for ip, or
// empty strings when unknown.
func (d *DB) Lookup(ip string) (country, city string) {
	if d == nil {
		return "", ""
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil || addr.IsLoopback() || addr.IsPrivate() || addr.IsUnspecified() {
		return "", ""
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.r == nil {
		return "", ""
	}
	var rec record
	if err := d.r.Lookup(addr.Unmap()).Decode(&rec); err != nil {
		return "", ""
	}
	return rec.Country.ISOCode, rec.City.Names.EN
}

func (d *DB) age() (time.Duration, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.r == nil {
		return 0, false
	}
	return time.Since(time.Unix(int64(d.r.Metadata.BuildEpoch), 0)), true
}

// Loop downloads the database when missing or older than a month, then
// checks again daily until ctx is done.
func (d *DB) Loop(ctx context.Context) {
	if d == nil {
		return
	}
	for {
		if age, ok := d.age(); !ok || age > maxAge {
			if err := d.update(ctx); err != nil {
				slog.Warn("geo: update database", "err", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(24 * time.Hour):
		}
	}
}

// update fetches this month's edition, or last month's when this one isn't
// published yet.
func (d *DB) update(ctx context.Context) error {
	if err := os.MkdirAll(d.dir, 0o755); err != nil {
		return err
	}
	// Leftovers of downloads cut short by a restart.
	if old, _ := filepath.Glob(filepath.Join(d.dir, fileName+".*.tmp")); len(old) > 0 {
		for _, f := range old {
			os.Remove(f)
		}
	}
	now := time.Now().UTC()
	var err error
	for _, t := range []time.Time{now, now.AddDate(0, 0, -now.Day())} {
		if err = d.download(ctx, d.urlFor(t)); err == nil {
			slog.Info("geo: database updated", "edition", t.Format("2006-01"))
			return d.open()
		}
	}
	return err
}

func (d *DB) download(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, res.Status)
	}
	zr, err := gzip.NewReader(res.Body)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(d.dir, fileName+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	n, err := io.Copy(tmp, io.LimitReader(zr, maxSize+1))
	if err == nil {
		dropCache(tmp)
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if n > maxSize {
		return fmt.Errorf("database larger than %d bytes", maxSize)
	}
	// Make sure it parses before replacing a working copy.
	r, err := openReader(tmp.Name())
	if err != nil {
		return fmt.Errorf("downloaded database: %w", err)
	}
	r.Close()
	return os.Rename(tmp.Name(), d.path())
}
