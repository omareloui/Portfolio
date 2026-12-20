package geo

import (
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLookupWithoutDatabase(t *testing.T) {
	var nilDB *DB
	if c, city := nilDB.Lookup("8.8.8.8"); c != "" || city != "" {
		t.Fatal("nil DB should find nothing")
	}
	d := Open(t.TempDir())
	defer d.Close()
	for _, ip := range []string{"8.8.8.8", "127.0.0.1", "10.0.0.1", "not an ip", ""} {
		if c, city := d.Lookup(ip); c != "" || city != "" {
			t.Errorf("%q: got %q %q", ip, c, city)
		}
	}
}

func TestBadDownloadKeepsNothing(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gz := gzip.NewWriter(w)
		gz.Write([]byte("not a maxmind database"))
		gz.Close()
	}))
	defer ts.Close()

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, fileName+".123.tmp"), []byte("stale"), 0o644)
	d := Open(dir)
	defer d.Close()
	d.urlFor = func(time.Time) string { return ts.URL }
	if err := d.update(context.Background()); err == nil {
		t.Fatal("invalid database accepted")
	}
	left, _ := filepath.Glob(filepath.Join(dir, "*"))
	if len(left) != 0 {
		t.Fatalf("files left behind: %v", left)
	}
}
