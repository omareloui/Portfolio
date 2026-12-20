package analytics

import (
	"cmp"
	"context"
	"database/sql"
	"slices"
	"time"
)

// Count is a number of hits and of distinct visitors behind them.
type Count struct {
	Hits, Visitors int64
}

// Summary is the headline numbers of a period.
type Summary struct {
	Kinds       map[string]Count
	Visitors    int64
	NewVisitors int64
}

// Row is one line of a breakdown.
type Row struct {
	Key string
	Count
}

// Point is one bucket of the time series.
type Point struct {
	Start           time.Time
	Views, Visitors int64
}

// Report is everything the admin analytics page shows for a period.
type Report struct {
	From, To time.Time
	// Approx is set when part of the period comes from daily rollups, so
	// visitor counts are sums of daily uniques rather than exact.
	Approx bool
	Now    Summary
	Prev   Summary
	// Bucket is the series step: "day", "week" or "month".
	Bucket string
	Series []Point
	Tops   map[string][]Row
}

// segment is part of a period served by one source: raw hits (exact) or
// daily rollups (whole days, [From, To)).
type segment struct {
	From, To time.Time
	Rolled   bool
}

// segments splits [from, to): raw hits cover it alone when they reach back
// far enough; otherwise rollups cover the rolled-up days and raw hits the
// rest.
func segments(ctx context.Context, r *sql.DB, now, from, to time.Time) ([]segment, error) {
	if !from.Before(to) {
		return nil, nil
	}
	if !from.Before(now.Add(-Retention).Add(day)) {
		return []segment{{From: from, To: to}}, nil
	}
	var last string
	if err := r.QueryRowContext(ctx, `SELECT coalesce(max(day), '') FROM hits_daily`).Scan(&last); err != nil {
		return nil, err
	}
	split := from.UTC().Truncate(day)
	if last != "" {
		t, err := time.Parse(dayFmt, last)
		if err != nil {
			return nil, err
		}
		split = t.Add(day)
	}
	switch {
	case !split.After(from):
		return []segment{{From: from, To: to}}, nil
	case !split.Before(to):
		return []segment{{From: from.UTC().Truncate(day), To: to, Rolled: true}}, nil
	}
	return []segment{{From: from.UTC().Truncate(day), To: split, Rolled: true}, {From: split, To: to}}, nil
}

func (s segment) dayArgs() (string, string) {
	// [From, To) over whole days; To may fall mid-day for the last one.
	to := s.To.UTC()
	if !to.Equal(to.Truncate(day)) {
		to = to.Truncate(day).Add(day)
	}
	return s.From.UTC().Format(dayFmt), to.Format(dayFmt)
}

// Summarize returns the headline numbers of [from, to) and whether any
// came from rollups.
func Summarize(ctx context.Context, r *sql.DB, now, from, to time.Time) (Summary, bool, error) {
	sum := Summary{Kinds: map[string]Count{}}
	segs, err := segments(ctx, r, now, from, to)
	if err != nil {
		return sum, false, err
	}
	approx := len(segs) > 1
	for _, s := range segs {
		var rows *sql.Rows
		var vis, nvis int64
		if s.Rolled {
			approx = true
			a, b := s.dayArgs()
			rows, err = r.QueryContext(ctx, `SELECT key, sum(hits), sum(visitors) FROM hits_daily
				WHERE metric = 'total' AND day >= ? AND day < ? GROUP BY key`, a, b)
			if err == nil {
				err = r.QueryRowContext(ctx, `SELECT
					coalesce(sum(visitors) FILTER (WHERE key = 'all'), 0),
					coalesce(sum(visitors) FILTER (WHERE key = 'new'), 0)
					FROM hits_daily WHERE metric = 'visitors' AND day >= ? AND day < ?`, a, b).Scan(&vis, &nvis)
			}
		} else {
			a, b := s.From.Unix(), s.To.Unix()
			rows, err = r.QueryContext(ctx, `SELECT kind, count(*), count(DISTINCT nullif(visitor, ''))
				FROM hits WHERE ts >= ? AND ts < ? GROUP BY kind`, a, b)
			if err == nil {
				err = r.QueryRowContext(ctx, `SELECT count(DISTINCT nullif(visitor, '')),
					count(DISTINCT CASE WHEN new = 1 THEN nullif(visitor, '') END)
					FROM hits WHERE ts >= ? AND ts < ?`, a, b).Scan(&vis, &nvis)
			}
		}
		if err != nil {
			if rows != nil {
				rows.Close()
			}
			return sum, approx, err
		}
		for rows.Next() {
			var k string
			var c Count
			if err := rows.Scan(&k, &c.Hits, &c.Visitors); err != nil {
				rows.Close()
				return sum, approx, err
			}
			p := sum.Kinds[k]
			sum.Kinds[k] = Count{Hits: p.Hits + c.Hits, Visitors: p.Visitors + c.Visitors}
		}
		if err := rows.Close(); err != nil {
			return sum, approx, err
		}
		sum.Visitors += vis
		sum.NewVisitors += nvis
	}
	return sum, approx, nil
}

// Daily returns pageviews and visitors per UTC day in [from, to), with
// empty days included.
func Daily(ctx context.Context, r *sql.DB, now, from, to time.Time) ([]Point, error) {
	byDay := map[string]Point{}
	segs, err := segments(ctx, r, now, from, to)
	if err != nil {
		return nil, err
	}
	for _, s := range segs {
		var rows *sql.Rows
		if s.Rolled {
			a, b := s.dayArgs()
			rows, err = r.QueryContext(ctx, `SELECT day,
				coalesce(sum(hits) FILTER (WHERE metric = 'total' AND key = 'pageview'), 0),
				coalesce(sum(visitors) FILTER (WHERE metric = 'visitors' AND key = 'all'), 0)
				FROM hits_daily
				WHERE ((metric = 'total' AND key = 'pageview') OR (metric = 'visitors' AND key = 'all'))
				AND day >= ? AND day < ? GROUP BY day`, a, b)
		} else {
			rows, err = r.QueryContext(ctx, `SELECT strftime('%Y-%m-%d', ts, 'unixepoch') AS d,
				count(*) FILTER (WHERE kind = 'pageview'), count(DISTINCT nullif(visitor, ''))
				FROM hits WHERE ts >= ? AND ts < ? GROUP BY d`, s.From.Unix(), s.To.Unix())
		}
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var d string
			var p Point
			if err := rows.Scan(&d, &p.Views, &p.Visitors); err != nil {
				rows.Close()
				return nil, err
			}
			o := byDay[d]
			byDay[d] = Point{Views: o.Views + p.Views, Visitors: o.Visitors + p.Visitors}
		}
		if err := rows.Close(); err != nil {
			return nil, err
		}
	}
	var out []Point
	for t := from.UTC().Truncate(day); t.Before(to); t = t.Add(day) {
		p := byDay[t.Format(dayFmt)]
		p.Start = t
		out = append(out, p)
	}
	return out, nil
}

// Bucketed groups daily points into weeks (Mondays) or months. Visitors
// become sums of daily uniques.
func Bucketed(daily []Point, bucket string) []Point {
	if bucket == "day" {
		return daily
	}
	var out []Point
	for _, p := range daily {
		start := p.Start
		switch bucket {
		case "week":
			start = start.AddDate(0, 0, -((int(start.Weekday()) + 6) % 7))
		case "month":
			start = time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC)
		}
		if n := len(out); n > 0 && out[n-1].Start.Equal(start) {
			out[n-1].Views += p.Views
			out[n-1].Visitors += p.Visitors
			continue
		}
		out = append(out, Point{Start: start, Views: p.Views, Visitors: p.Visitors})
	}
	return out
}

// Top returns the largest keys of a breakdown in [from, to), empty keys
// included (shown as "unknown"/"direct").
func Top(ctx context.Context, r *sql.DB, now, from, to time.Time, metric string, limit int) ([]Row, error) {
	var d dim
	for _, x := range dims {
		if x.Metric == metric {
			d = x
		}
	}
	if d.Metric == "" {
		return nil, nil
	}
	segs, err := segments(ctx, r, now, from, to)
	if err != nil {
		return nil, err
	}
	// Merging partial top lists from two sources needs some headroom.
	fetch := limit
	if len(segs) > 1 {
		fetch = limit * 5
	}
	merged := map[string]Count{}
	for _, s := range segs {
		var rows *sql.Rows
		if s.Rolled {
			a, b := s.dayArgs()
			rows, err = r.QueryContext(ctx, `SELECT key, sum(hits) AS n, sum(visitors) FROM hits_daily
				WHERE metric = ? AND day >= ? AND day < ? GROUP BY key ORDER BY n DESC, key LIMIT ?`,
				d.Metric, a, b, fetch)
		} else {
			rows, err = r.QueryContext(ctx, `SELECT `+d.Expr+` AS k, count(*) AS n, count(DISTINCT nullif(visitor, ''))
				FROM hits WHERE kind = ? AND ts >= ? AND ts < ? GROUP BY k ORDER BY n DESC, k LIMIT ?`,
				d.Kind, s.From.Unix(), s.To.Unix(), fetch)
		}
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var k string
			var c Count
			if err := rows.Scan(&k, &c.Hits, &c.Visitors); err != nil {
				rows.Close()
				return nil, err
			}
			o := merged[k]
			merged[k] = Count{Hits: o.Hits + c.Hits, Visitors: o.Visitors + c.Visitors}
		}
		if err := rows.Close(); err != nil {
			return nil, err
		}
	}
	out := make([]Row, 0, len(merged))
	for k, c := range merged {
		out = append(out, Row{Key: k, Count: c})
	}
	slices.SortFunc(out, func(a, b Row) int {
		if c := cmp.Compare(b.Hits, a.Hits); c != 0 {
			return c
		}
		return cmp.Compare(a.Key, b.Key)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// Metrics lists the breakdowns Top accepts, in display order.
func Metrics() []string {
	out := make([]string, len(dims))
	for i, d := range dims {
		out[i] = d.Metric
	}
	return out
}

// Build assembles the full report for [from, to), with the period of the
// same length before it for comparison.
func Build(ctx context.Context, r *sql.DB, now, from, to time.Time, bucket string, limit int) (*Report, error) {
	rep := &Report{From: from, To: to, Bucket: bucket, Tops: map[string][]Row{}}
	var err error
	if rep.Now, rep.Approx, err = Summarize(ctx, r, now, from, to); err != nil {
		return nil, err
	}
	span := to.Sub(from)
	if rep.Prev, _, err = Summarize(ctx, r, now, from.Add(-span), from); err != nil {
		return nil, err
	}
	daily, err := Daily(ctx, r, now, from, to)
	if err != nil {
		return nil, err
	}
	rep.Series = Bucketed(daily, bucket)
	for _, m := range Metrics() {
		if rep.Tops[m], err = Top(ctx, r, now, from, to, m, limit); err != nil {
			return nil, err
		}
	}
	return rep, nil
}

// Since is the start of the first day with any data, or zero without any.
func Since(ctx context.Context, r *sql.DB) (time.Time, error) {
	var first string
	if err := r.QueryRowContext(ctx, `SELECT coalesce(min(day), '') FROM hits_daily`).Scan(&first); err != nil {
		return time.Time{}, err
	}
	if first != "" {
		return time.Parse(dayFmt, first)
	}
	var ts int64
	if err := r.QueryRowContext(ctx, `SELECT coalesce(min(ts), 0) FROM hits`).Scan(&ts); err != nil || ts == 0 {
		return time.Time{}, err
	}
	return time.Unix(ts, 0).UTC().Truncate(day), nil
}
