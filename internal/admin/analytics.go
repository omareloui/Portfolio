package admin

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/omareloui/portfolio/internal/analytics"
	"github.com/omareloui/portfolio/internal/i18n"
)

const dayDur = 24 * time.Hour

// RangeOpt is one of the period links above the report.
type RangeOpt struct {
	Key, Label string
}

var analyticsRanges = []RangeOpt{
	{"7d", "7 days"}, {"30d", "30 days"}, {"90d", "90 days"}, {"12m", "12 months"}, {"all", "All time"},
}

// KPI is a headline tile.
type KPI struct {
	Label, Value, Delta, Hint string
	// Trend is "up", "down" or "" (flat / no comparison).
	Trend string
}

// Chart is a server-rendered SVG of pageviews (bars) and visitors (line).
type Chart struct {
	W, H     int
	Bars     []ChartBar
	Line     string // polyline points
	Max      int64
	From, To string
	Empty    bool
}

type ChartBar struct {
	X, Y, W, H float64
	Title      string
}

// TopTable is one breakdown.
type TopTable struct {
	Title, KeyLabel string
	Rows            []TopRow
}

type TopRow struct {
	Label, Href    string
	Hits, Visitors int64
	Pct            int // share of the table's largest row, for the bar
}

// AnalyticsView is everything the analytics page renders.
type AnalyticsView struct {
	Range   string
	Ranges  []RangeOpt
	Period  string
	Approx  bool
	KPIs    []KPI
	Chart   Chart
	Bucket  string
	Tables  []TopTable
	Outlink TopTable
}

// Snapshot is the small analytics card on the overview.
type Snapshot struct {
	Views, Visitors int64
	Spark           string // polyline points, 120×28
}

func (a *Admin) analyticsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := time.Now().UTC()
	today := now.Truncate(dayDur)

	key := r.URL.Query().Get("range")
	from, bucket := today.AddDate(0, 0, -29), "day"
	switch key {
	case "7d":
		from = today.AddDate(0, 0, -6)
	case "90d":
		from = today.AddDate(0, 0, -89)
	case "12m":
		from, bucket = today.AddDate(0, 0, -364), "week"
	case "all":
		since, err := analytics.Since(ctx, a.cfg.DB.R)
		if err != nil {
			a.cfg.OnError(w, r, err)
			return
		}
		from = today
		if !since.IsZero() && since.Before(today) {
			from = since
		}
		switch span := today.Sub(from); {
		case span > 400*dayDur:
			bucket = "month"
		case span > 90*dayDur:
			bucket = "week"
		}
	default:
		key = "30d"
	}

	rep, err := analytics.Build(ctx, a.cfg.DB.R, now, from, now, bucket, 10)
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	v := AnalyticsView{
		Range: key, Ranges: analyticsRanges, Approx: rep.Approx, Bucket: bucket,
		Period: from.Format("2 Jan 2006") + " – " + now.Format("2 Jan 2006") + " (UTC)",
		KPIs:   kpis(rep, key != "all"),
		Chart:  chart(rep.Series, bucket),
	}
	titles := map[string][2]string{
		"path": {"Pages", "Page"}, "referrer": {"Referrers", "Source"}, "country": {"Countries", "Country"},
		"city": {"Cities", "City"}, "device": {"Devices", "Device"}, "browser": {"Browsers", "Browser"},
		"os": {"Operating systems", "OS"}, "lang": {"Languages", "Language"}, "outbound": {"Outbound links", "Link"},
	}
	for _, m := range analytics.Metrics() {
		t := TopTable{Title: titles[m][0], KeyLabel: titles[m][1], Rows: topRows(m, rep.Tops[m])}
		if m == "outbound" {
			v.Outlink = t
			continue
		}
		v.Tables = append(v.Tables, t)
	}
	msg, kind := flash(r)
	a.page(w, r, http.StatusOK, "analytics", func() error {
		return Analytics(a.chrome("Analytics"), v, msg, kind).Render(ctx, w)
	})
}

// snapshot is the last 7 days for the overview card.
func (a *Admin) snapshot(r *http.Request) (Snapshot, error) {
	now := time.Now().UTC()
	from := now.Truncate(dayDur).AddDate(0, 0, -6)
	sum, _, err := analytics.Summarize(r.Context(), a.cfg.DB.R, now, from, now)
	if err != nil {
		return Snapshot{}, err
	}
	daily, err := analytics.Daily(r.Context(), a.cfg.DB.R, now, from, now)
	if err != nil {
		return Snapshot{}, err
	}
	var hi int64 = 1
	for _, p := range daily {
		hi = max(hi, p.Views)
	}
	var pts []string
	for i, p := range daily {
		x := float64(i) * 120 / float64(max(len(daily)-1, 1))
		y := 26 - float64(p.Views)*24/float64(hi)
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", x, y))
	}
	return Snapshot{
		Views: sum.Kinds[analytics.Pageview].Hits, Visitors: sum.Visitors, Spark: strings.Join(pts, " "),
	}, nil
}

func kpis(rep *analytics.Report, compare bool) []KPI {
	n, p := rep.Now, rep.Prev
	tile := func(label string, cur, prev int64, hint string) KPI {
		k := KPI{Label: label, Value: fmtInt(cur), Hint: hint}
		if !compare {
			return k
		}
		switch {
		case prev == 0 && cur == 0:
			k.Delta = "—"
		case prev == 0:
			k.Delta, k.Trend = "new", "up"
		default:
			d := math.Round(float64(cur-prev) * 100 / float64(prev))
			k.Delta = fmt.Sprintf("%+.0f%%", d)
			if d > 0 {
				k.Trend = "up"
			} else if d < 0 {
				k.Trend = "down"
			}
		}
		return k
	}
	// Visitors are only identified once they accept cookies.
	visHint := "browsers that accepted cookies"
	if rep.Approx {
		visHint += "; approx.: sum of daily uniques"
	}
	returning := max(n.Visitors-n.NewVisitors, 0)
	return []KPI{
		tile("Pageviews", n.Kinds[analytics.Pageview].Hits, p.Kinds[analytics.Pageview].Hits, ""),
		tile("Visitors", n.Visitors, p.Visitors, visHint),
		tile("New visitors", n.NewVisitors, p.NewVisitors, visHint),
		tile("Returning", returning, max(p.Visitors-p.NewVisitors, 0), visHint),
		tile("Resume downloads", n.Kinds[analytics.Resume].Hits, p.Kinds[analytics.Resume].Hits, ""),
		tile("Outbound clicks", n.Kinds[analytics.Outbound].Hits, p.Kinds[analytics.Outbound].Hits, ""),
		tile("Guestbook signs", n.Kinds[analytics.Sign].Hits, p.Kinds[analytics.Sign].Hits, ""),
		tile("Hearts", n.Kinds[analytics.Heart].Hits, p.Kinds[analytics.Heart].Hits, ""),
	}
}

func chart(series []analytics.Point, bucket string) Chart {
	c := Chart{W: 720, H: 180, Empty: true}
	if len(series) == 0 {
		return c
	}
	for _, p := range series {
		c.Max = max(c.Max, p.Views, p.Visitors)
		if p.Views > 0 || p.Visitors > 0 {
			c.Empty = false
		}
	}
	scale := float64(c.Max)
	if scale == 0 {
		scale = 1
	}
	const pad = 4.0
	slot := float64(c.W) / float64(len(series))
	bw := max(slot*0.7, 1)
	plot := float64(c.H) - pad
	var pts []string
	for i, p := range series {
		x := float64(i) * slot
		h := float64(p.Views) / scale * plot
		c.Bars = append(c.Bars, ChartBar{
			X: x + (slot-bw)/2, Y: float64(c.H) - h, W: bw, H: h,
			Title: fmt.Sprintf("%s: %s views, %s visitors", bucketLabel(p.Start, bucket), fmtInt(p.Views), fmtInt(p.Visitors)),
		})
		y := float64(c.H) - float64(p.Visitors)/scale*plot
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", x+slot/2, y))
	}
	c.Line = strings.Join(pts, " ")
	c.From = bucketLabel(series[0].Start, bucket)
	c.To = bucketLabel(series[len(series)-1].Start, bucket)
	return c
}

func bucketLabel(t time.Time, bucket string) string {
	switch bucket {
	case "week":
		return "week of " + t.Format("2 Jan 2006")
	case "month":
		return t.Format("Jan 2006")
	}
	return t.Format("Mon 2 Jan")
}

func topRows(metric string, rows []analytics.Row) []TopRow {
	var hi int64 = 1
	for _, r := range rows {
		hi = max(hi, r.Hits)
	}
	out := make([]TopRow, 0, len(rows))
	for _, r := range rows {
		label, href := keyLabel(metric, r.Key)
		out = append(out, TopRow{
			Label: label, Href: href, Hits: r.Hits, Visitors: r.Visitors,
			Pct: int(math.Round(float64(r.Hits) * 100 / float64(hi))),
		})
	}
	return out
}

func keyLabel(metric, key string) (label, href string) {
	switch metric {
	case "path":
		if key == "" {
			return "Unknown", ""
		}
		return key, key
	case "referrer":
		if key == "" {
			return "Direct / none", ""
		}
		return key, "https://" + key
	case "country":
		if key == "" {
			return "Unknown", ""
		}
		return flag(key) + " " + key, ""
	case "city":
		cc, city, ok := strings.Cut(key, "|")
		if !ok || city == "" {
			return "Unknown", ""
		}
		return flag(cc) + " " + city, ""
	case "lang":
		if key == "" {
			return "Unknown", ""
		}
		return i18n.Parse(key).Name(), ""
	case "outbound":
		return strings.TrimPrefix(strings.TrimPrefix(key, "https://"), "http://"), key
	}
	if key == "" {
		return "Unknown", ""
	}
	return key, ""
}

// flag turns an ISO country code into its emoji flag.
func flag(cc string) string {
	if len(cc) != 2 {
		return ""
	}
	var b strings.Builder
	for _, r := range strings.ToUpper(cc) {
		if r < 'A' || r > 'Z' {
			return ""
		}
		b.WriteRune(0x1F1E6 + unicode.ToUpper(r) - 'A')
	}
	return b.String()
}

// fmtInt groups thousands: 12345 → "12,345".
func fmtInt(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		s = "-" + s
	}
	return s
}

func pct(v int) string { return strconv.Itoa(v) + "%" }

func fnum(f float64) string { return strconv.FormatFloat(f, 'f', 1, 64) }
