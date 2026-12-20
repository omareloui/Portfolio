package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/a-h/templ"
	"github.com/andybalholm/brotli"

	"github.com/omareloui/portfolio/internal/assets"
	"github.com/omareloui/portfolio/internal/content"
	"github.com/omareloui/portfolio/internal/i18n"
	"github.com/omareloui/portfolio/internal/view"
)

// renderedPage is a fully rendered page in all three encodings. Pages only
// change when the content snapshot (or the resume size) changes, so we render
// once and serve bytes from memory; a request is a map lookup + write.
type renderedPage struct {
	raw, gz, br []byte
	etag        string
}

type pageSet struct {
	pages map[string]*renderedPage
	year  int
}

type pageCache struct {
	cur   atomic.Pointer[pageSet]
	mu    sync.Mutex // serializes rebuilds
	build func(year int) (map[string]templ.Component, error)
}

func encodePage(ctx context.Context, c templ.Component) (*renderedPage, error) {
	var raw bytes.Buffer
	raw.Grow(48 << 10)
	if err := c.Render(ctx, &raw); err != nil {
		return nil, err
	}

	var gz bytes.Buffer
	gw, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	gw.Write(raw.Bytes())
	gw.Close()

	// Max quality, but a window sized to the page (≤128 KB) instead of the
	// default 4 MB, which cuts the compressor's peak memory several-fold.
	var br bytes.Buffer
	bw := brotli.NewWriterOptions(&br, brotli.WriterOptions{Quality: brotli.BestCompression, LGWin: 17})
	bw.Write(raw.Bytes())
	bw.Close()

	sum := sha256.Sum256(raw.Bytes())
	return &renderedPage{
		// Clip capacity so the cache holds exactly the bytes it serves.
		raw:  bytes.Clone(raw.Bytes()),
		gz:   bytes.Clone(gz.Bytes()),
		br:   bytes.Clone(br.Bytes()),
		etag: base64.RawURLEncoding.EncodeToString(sum[:12]),
	}, nil
}

// rebuild re-renders every cached page.
func (pc *pageCache) rebuild(ctx context.Context) error {
	pc.mu.Lock()
	defer pc.mu.Unlock()
	return pc.rebuildLocked(ctx)
}

func (pc *pageCache) rebuildLocked(ctx context.Context) error {
	start := time.Now()
	year := time.Now().Year()

	comps, err := pc.build(year)
	if err != nil {
		return err
	}
	set := &pageSet{pages: make(map[string]*renderedPage, len(comps)), year: year}
	var size int
	for path, c := range comps {
		p, err := encodePage(ctx, c)
		if err != nil {
			return fmt.Errorf("render %s: %w", path, err)
		}
		set.pages[path] = p
		size += len(p.raw) + len(p.gz) + len(p.br)
	}
	pc.cur.Store(set)
	slog.Debug("pages rendered", "pages", len(set.pages), "bytes", size, "took", time.Since(start))
	return nil
}

// ready reports whether the first render has finished.
func (pc *pageCache) ready() bool { return pc.cur.Load() != nil }

func (pc *pageCache) get(path string) *renderedPage {
	set := pc.cur.Load()
	if set == nil {
		return nil
	}
	if set.year != time.Now().Year() { // keep the footer © current
		set = pc.rebuildForYear()
	}
	return set.pages[path]
}

// rebuildForYear re-renders once when the year rolls over. Requests that
// queued on the lock see the fresh set and skip their own rebuild.
func (pc *pageCache) rebuildForYear() *pageSet {
	pc.mu.Lock()
	defer pc.mu.Unlock()
	if pc.cur.Load().year != time.Now().Year() {
		if err := pc.rebuildLocked(context.Background()); err != nil {
			slog.Error("rebuild pages", "err", err)
		}
	}
	return pc.cur.Load()
}

// serve writes a cached page, honoring If-None-Match and Accept-Encoding.
func (p *renderedPage) serve(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Set("Vary", "Accept-Encoding")

	body, etag := p.raw, p.etag
	switch assets.PickEncoding(r.Header.Get("Accept-Encoding")) {
	case "br":
		body, etag = p.br, etag+"-br"
		h.Set("Content-Encoding", "br")
	case "gzip":
		body, etag = p.gz, etag+"-gz"
		h.Set("Content-Encoding", "gzip")
	}
	etag = `"` + etag + `"`
	h.Set("ETag", etag)

	if match := r.Header.Get("If-None-Match"); match != "" && etagMatch(match, etag) {
		h.Del("Content-Encoding")
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		w.Write(body)
	}
}

func etagMatch(header, etag string) bool {
	if header == "*" {
		return true
	}
	for tag := range strings.SplitSeq(header, ",") {
		if strings.TrimPrefix(strings.TrimSpace(tag), "W/") == etag {
			return true
		}
	}
	return false
}

// pageComponents builds the cacheable pages for every language, keyed by
// their localized path ("/", "/es/personal", …).
func (s *Server) pageComponents(all content.Snapshots, year int) map[string]templ.Component {
	langs := all[i18n.EN].Settings.Langs
	pages := make(map[string]templ.Component, 4*len(langs))
	for _, l := range langs {
		snap := all[l]
		base := view.Page{Lang: l, CSS: s.assets.Manifest["main.css"], JS: s.assets.Manifest["main.js"], Year: year, ScrollTop: true}

		home := base
		home.Path = "/"
		home.Gallery = true

		personal := base
		personal.Path = "/personal"
		personal.Gallery = true // hobby and tinkering photos
		personal.Title = snap.T("personal.title")
		personal.Description = snap.T("personal.description")

		gb := base
		gb.Path = "/guestbook"
		gb.Title = snap.T("guestbook.title")
		gb.Description = snap.T("guestbook.description")

		priv := base
		priv.Path = "/privacy"
		priv.Title = snap.T("privacy.title")
		priv.Description = snap.T("privacy.description")

		pages[l.Href("/")] = view.Home(home, snap, view.HomeExtra{ResumeLabel: s.resume.label(snap)})
		if snap.Settings.Shown("guestbook") {
			pages[l.Href("/guestbook")] = view.Guestbook(gb, snap)
		}
		pages[l.Href("/privacy")] = view.Privacy(priv, snap)
		if !snap.Settings.PersonalDisabled {
			pages[l.Href("/personal")] = view.Personal(personal, snap)
		}
	}
	return pages
}
