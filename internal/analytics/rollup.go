package analytics

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/omareloui/portfolio/internal/db"
)

const day = 24 * time.Hour

const dayFmt = "2006-01-02"

// dim is a breakdown shown in the admin, rolled up per day.
type dim struct {
	Metric string // hits_daily.metric
	Expr   string // SQL over hits giving the key
	Kind   string // hits counted
}

// cityExpr keys a city by its country too ("EG|Cairo"): names repeat.
const cityExpr = "CASE WHEN city = '' THEN '' ELSE country || '|' || city END"

var dims = []dim{
	{"path", "path", Pageview},
	{"referrer", "referrer", Pageview},
	{"country", "country", Pageview},
	{"city", cityExpr, Pageview},
	{"device", "device", Pageview},
	{"browser", "browser", Pageview},
	{"os", "os", Pageview},
	{"lang", "lang", Pageview},
	{"outbound", "target", Outbound},
}

// RunMaintenance rolls up and purges now, then hourly until ctx is done.
func RunMaintenance(ctx context.Context, d *db.DB) {
	for {
		if err := Rollup(ctx, d, time.Now()); err != nil && ctx.Err() == nil {
			slog.Error("analytics: rollup", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}

// Rollup summarises every finished (UTC) day not rolled up yet into
// hits_daily, then deletes raw hits older than Retention.
func Rollup(ctx context.Context, d *db.DB, now time.Time) error {
	today := now.UTC().Truncate(day)
	start, err := nextUnrolled(ctx, d.WQ)
	if err != nil {
		return err
	}
	if !start.IsZero() {
		for t := start; t.Before(today); t = t.Add(day) {
			if err := rollDay(ctx, d.W, t); err != nil {
				return err
			}
		}
	}
	n, err := d.WQ.PurgeHits(ctx, now.Add(-Retention).Unix())
	if err != nil {
		return err
	}
	if n > 0 {
		slog.Debug("analytics: purged old hits", "n", n)
	}
	return nil
}

// nextUnrolled is the first day without a rollup, or zero when there are
// no hits at all.
func nextUnrolled(ctx context.Context, q *db.Queries) (time.Time, error) {
	last, err := q.LastRolledDay(ctx)
	if err != nil {
		return time.Time{}, err
	}
	if last != "" {
		t, err := time.Parse(dayFmt, last)
		if err != nil {
			return time.Time{}, err
		}
		return t.Add(day), nil
	}
	first, err := q.FirstHitTS(ctx)
	if err != nil || first == 0 {
		return time.Time{}, err
	}
	return time.Unix(first, 0).UTC().Truncate(day), nil
}

// rollDay replaces the rollup of the UTC day starting at t. Every kind gets
// a 'total' row (zero included), which also marks the day as done.
func rollDay(ctx context.Context, w *sql.DB, t time.Time) error {
	tx, err := w.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	dayKey := t.Format(dayFmt)
	from, to := t.Unix(), t.Add(day).Unix()
	exec := func(q string, args ...any) error {
		_, err := tx.ExecContext(ctx, q, args...)
		return err
	}
	if err := exec(`DELETE FROM hits_daily WHERE day = ?`, dayKey); err != nil {
		return err
	}
	for _, k := range Kinds {
		if err := exec(`INSERT INTO hits_daily (day, metric, key, hits, visitors)
			SELECT ?, 'total', ?, count(*), count(DISTINCT nullif(visitor, ''))
			FROM hits WHERE kind = ? AND ts >= ? AND ts < ?`, dayKey, k, k, from, to); err != nil {
			return err
		}
	}
	if err := exec(`INSERT INTO hits_daily (day, metric, key, hits, visitors)
		SELECT ?, 'visitors', 'all', count(*), count(DISTINCT nullif(visitor, ''))
		FROM hits WHERE ts >= ? AND ts < ?`, dayKey, from, to); err != nil {
		return err
	}
	if err := exec(`INSERT INTO hits_daily (day, metric, key, hits, visitors)
		SELECT ?, 'visitors', 'new', count(*), count(DISTINCT nullif(visitor, ''))
		FROM hits WHERE new = 1 AND ts >= ? AND ts < ?`, dayKey, from, to); err != nil {
		return err
	}
	for _, d := range dims {
		if err := exec(`INSERT INTO hits_daily (day, metric, key, hits, visitors)
			SELECT ?, ?, `+d.Expr+` AS k, count(*), count(DISTINCT nullif(visitor, ''))
			FROM hits WHERE kind = ? AND ts >= ? AND ts < ? GROUP BY k`,
			dayKey, d.Metric, d.Kind, from, to); err != nil {
			return err
		}
	}
	return tx.Commit()
}
