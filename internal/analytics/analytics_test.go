package analytics

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/omareloui/portfolio/internal/db"
)

func TestParseUA(t *testing.T) {
	for _, tc := range []struct {
		ua   string
		want Agent
	}{
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36 Edg/140.0.0.0", Agent{Browser: "Edge", OS: "Windows", Device: "Desktop"}},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1", Agent{Browser: "Safari", OS: "iOS", Device: "Mobile"}},
		{"Mozilla/5.0 (iPad; CPU OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/140.0 Mobile/15E148 Safari/604.1", Agent{Browser: "Chrome", OS: "iOS", Device: "Tablet"}},
		{"Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Mobile Safari/537.36", Agent{Browser: "Chrome", OS: "Android", Device: "Mobile"}},
		{"Mozilla/5.0 (Linux; Android 14; SM-X710) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0 Safari/537.36", Agent{Browser: "Samsung Internet", OS: "Android", Device: "Tablet"}},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 14.6; rv:133.0) Gecko/20100101 Firefox/133.0", Agent{Browser: "Firefox", OS: "macOS", Device: "Desktop"}},
		{"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36 OPR/120.0", Agent{Browser: "Opera", OS: "Linux", Device: "Desktop"}},
		{"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)", Agent{Bot: true}},
		{"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; GPTBot/1.2; +https://openai.com/gptbot)", Agent{Bot: true}},
		{"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/140.0 Safari/537.36", Agent{Bot: true}},
		{"curl/8.9.1", Agent{Bot: true}},
		{"", Agent{Bot: true}},
	} {
		if got := ParseUA(tc.ua); got != tc.want {
			t.Errorf("%q:\n got %+v\nwant %+v", tc.ua, got, tc.want)
		}
	}
}

func openDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func TestRollupAndReports(t *testing.T) {
	ctx := context.Background()
	d := openDB(t)
	r := NewRecorder(d)
	now := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)
	today := now.Truncate(day)
	chrome := Agent{Browser: "Chrome", OS: "Linux", Device: "Desktop"}

	old := today.AddDate(0, 0, -120).Add(10 * time.Hour) // past raw retention
	// Old day: visitor a twice (new, then returning), visitor b once.
	r.Record(Hit{Time: old, Kind: Pageview, Path: "/", Lang: "en", Visitor: "a", New: true, Country: "EG", City: "Cairo", Agent: chrome})
	r.Record(Hit{Time: old.Add(time.Hour), Kind: Pageview, Path: "/personal", Lang: "en", Visitor: "a", Agent: chrome})
	r.Record(Hit{Time: old, Kind: Pageview, Path: "/", Lang: "es", Visitor: "b", New: true, Referrer: "google.com", Country: "ES", Agent: chrome})
	r.Record(Hit{Time: old, Kind: Resume, Visitor: "b"})
	// Yesterday and today: visitor a back.
	r.Record(Hit{Time: today.Add(-2 * time.Hour), Kind: Pageview, Path: "/", Lang: "en", Visitor: "a", Agent: chrome})
	r.Record(Hit{Time: today.Add(time.Hour), Kind: Pageview, Path: "/guestbook", Lang: "en", Visitor: "a", Agent: chrome})
	r.Record(Hit{Time: today.Add(time.Hour), Kind: Outbound, Path: "/", Target: "https://github.com/x", Visitor: "a"})
	if err := r.Flush(ctx); err != nil {
		t.Fatal(err)
	}

	for range 2 { // idempotent
		if err := Rollup(ctx, d, now); err != nil {
			t.Fatal(err)
		}
	}

	var raw, rolledDays int
	d.R.QueryRow(`SELECT count(*) FROM hits`).Scan(&raw)
	d.R.QueryRow(`SELECT count(DISTINCT day) FROM hits_daily`).Scan(&rolledDays)
	if raw != 3 {
		t.Errorf("raw hits after purge: %d, want 3", raw)
	}
	if rolledDays != 120 { // from the old day through yesterday
		t.Errorf("rolled days: %d, want 120", rolledDays)
	}

	// Last 7 days: raw only, exact.
	sum, approx, err := Summarize(ctx, d.R, now, today.AddDate(0, 0, -6), now)
	if err != nil {
		t.Fatal(err)
	}
	if approx || sum.Kinds[Pageview].Hits != 2 || sum.Visitors != 1 || sum.Kinds[Outbound].Hits != 1 {
		t.Errorf("7d: approx=%v %+v", approx, sum)
	}

	// All time: rollups (old day + yesterday) + raw today.
	from := today.AddDate(0, 0, -120)
	rep, err := Build(ctx, d.R, now, from, now, "week", 10)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Approx {
		t.Error("all-time report should be approximate")
	}
	if got := rep.Now.Kinds[Pageview].Hits; got != 5 {
		t.Errorf("all-time pageviews: %d, want 5", got)
	}
	if got := rep.Now.Kinds[Resume].Hits; got != 1 {
		t.Errorf("all-time resumes: %d, want 1", got)
	}
	if rep.Now.NewVisitors != 2 {
		t.Errorf("new visitors: %d, want 2", rep.Now.NewVisitors)
	}
	var views int64
	for _, p := range rep.Series {
		views += p.Views
	}
	if views != 5 {
		t.Errorf("series views: %d, want 5", views)
	}
	paths := rep.Tops["path"]
	if len(paths) == 0 || paths[0].Key != "/" || paths[0].Hits != 3 {
		t.Errorf("top paths: %+v", paths)
	}
	found := false
	for _, row := range rep.Tops["city"] {
		found = found || row.Key == "EG|Cairo"
	}
	if !found {
		t.Errorf("EG|Cairo missing from %+v", rep.Tops["city"])
	}
	if o := rep.Tops["outbound"]; len(o) != 1 || o[0].Key != "https://github.com/x" {
		t.Errorf("outbound: %+v", o)
	}
}
