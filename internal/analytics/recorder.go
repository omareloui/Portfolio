// Package analytics records site interactions (pageviews, resume downloads,
// outbound clicks, guestbook activity) in SQLite and summarises them for the
// admin. It replaces Google Analytics.
package analytics

import (
	"context"
	"log/slog"
	"time"

	"github.com/omareloui/portfolio/internal/db"
)

// Hit kinds.
const (
	Pageview = "pageview"
	Resume   = "resume"
	Outbound = "outbound"
	Sign     = "sign"
	Heart    = "heart"
)

// Kinds lists every hit kind, in display order.
var Kinds = []string{Pageview, Resume, Outbound, Sign, Heart}

// Retention is how long raw hits are kept; daily rollups are kept forever.
const Retention = 90 * 24 * time.Hour

// Hit is one tracked interaction.
type Hit struct {
	Time     time.Time
	Kind     string
	Path     string
	Lang     string
	Target   string
	Referrer string
	Visitor  string
	New      bool
	Country  string
	City     string
	Agent    Agent
}

// Recorder buffers hits and writes them in batches, so tracking never
// blocks or slows a request. When the buffer is full, hits are dropped.
type Recorder struct {
	db *db.DB
	ch chan Hit
}

func NewRecorder(d *db.DB) *Recorder {
	return &Recorder{db: d, ch: make(chan Hit, 1024)}
}

// Record queues h; it never blocks.
func (r *Recorder) Record(h Hit) {
	if h.Time.IsZero() {
		h.Time = time.Now()
	}
	select {
	case r.ch <- h:
	default:
		slog.Warn("analytics: buffer full, dropping hit", "kind", h.Kind)
	}
}

// Run writes queued hits every couple of seconds until ctx is done, then
// writes what is left.
func (r *Recorder) Run(ctx context.Context) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			if err := r.Flush(context.Background()); err != nil {
				slog.Error("analytics: final flush", "err", err)
			}
			return
		case <-t.C:
			if err := r.Flush(ctx); err != nil {
				slog.Error("analytics: flush", "err", err)
			}
		}
	}
}

// Flush writes every queued hit in one transaction.
func (r *Recorder) Flush(ctx context.Context) error {
	var batch []Hit
	for len(batch) < cap(r.ch) {
		select {
		case h := <-r.ch:
			batch = append(batch, h)
			continue
		default:
		}
		break
	}
	if len(batch) == 0 {
		return nil
	}
	tx, err := r.db.W.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := db.New(tx)
	for _, h := range batch {
		var isNew int64
		if h.New {
			isNew = 1
		}
		if err := q.InsertHit(ctx, db.InsertHitParams{
			Ts: h.Time.Unix(), Kind: h.Kind, Path: h.Path, Lang: h.Lang, Target: h.Target,
			Referrer: h.Referrer, Visitor: h.Visitor, New: isNew, Country: h.Country, City: h.City,
			Device: h.Agent.Device, Browser: h.Agent.Browser, Os: h.Agent.OS,
		}); err != nil {
			return err
		}
	}
	return tx.Commit()
}
