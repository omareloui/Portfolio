package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/omareloui/portfolio/internal/content"
)

const (
	resumeTTL      = time.Hour
	resumeMaxBytes = 5 << 20
	resumeFilename = "Omar-Eloui-Resume.pdf"
)

// resume proxies the CV PDF (exported from Google Docs) and keeps the latest
// copy in memory, so /resume is a real download with a known size and the
// home page can show it without a client-side fetch.
type resume struct {
	client   *http.Client
	onChange func() // called when the size label changes

	mu      sync.RWMutex
	url     string
	pdf     []byte
	etag    string
	fetched time.Time // last attempt (failures are back-dated, see fetch)
	busy    bool

	fetchedOK time.Time // last successful download
}

func newResume(onChange func()) *resume {
	return &resume{client: &http.Client{Timeout: 20 * time.Second}, onChange: onChange}
}

func (rs *resume) label(s *content.Snapshot) string {
	rs.mu.RLock()
	defer rs.mu.RUnlock()
	if len(rs.pdf) == 0 {
		return s.T("resume.download")
	}
	return s.Tf("resume.download_size", "kb", strconv.Itoa((len(rs.pdf)+512)/1024))
}

// setURL updates the source and refetches when it changed.
func (rs *resume) setURL(url string) {
	rs.mu.Lock()
	changed := rs.url != url
	rs.url = url
	if changed {
		rs.fetched = time.Time{}
	}
	rs.mu.Unlock()
	if changed {
		go rs.refresh(context.Background())
	}
}

// refresh downloads the PDF if the cached copy is stale. Concurrent calls
// collapse into one.
func (rs *resume) refresh(ctx context.Context) {
	if err := rs.fetch(ctx, false); err != nil {
		slog.Warn("resume fetch failed", "err", err)
	}
}

// Refresh downloads the PDF now, ignoring the TTL. The admin uses it to pick
// up an edited resume without waiting for the hourly fetch.
func (rs *resume) Refresh(ctx context.Context) error {
	return rs.fetch(ctx, true)
}

// Status describes the cached copy for the admin, e.g. "87 KB, fetched 14:02 UTC".
func (rs *resume) Status() string {
	rs.mu.RLock()
	defer rs.mu.RUnlock()
	switch {
	case rs.url == "":
		return "No resume URL set."
	case len(rs.pdf) == 0:
		return "Not cached yet; /resume redirects to the source."
	}
	return fmt.Sprintf("%d KB, fetched %s.", (len(rs.pdf)+512)/1024, rs.fetchedOK.UTC().Format("2006-01-02 15:04 UTC"))
}

var errResumeBusy = errors.New("a fetch is already running, try again in a moment")

func (rs *resume) fetch(ctx context.Context, force bool) error {
	rs.mu.Lock()
	if rs.url == "" {
		rs.mu.Unlock()
		if force {
			return errors.New("no resume URL set")
		}
		return nil
	}
	if rs.busy {
		rs.mu.Unlock()
		if force {
			return errResumeBusy
		}
		return nil
	}
	if !force && time.Since(rs.fetched) < resumeTTL {
		rs.mu.Unlock()
		return nil
	}
	rs.busy = true
	url := rs.url
	rs.mu.Unlock()

	pdf, err := rs.download(ctx, url)

	rs.mu.Lock()
	rs.busy = false
	if err != nil {
		// Retry in a few minutes rather than hammering Google on every hit.
		rs.fetched = time.Now().Add(-resumeTTL + 5*time.Minute)
		rs.mu.Unlock()
		return err
	}
	oldSize := len(rs.pdf)
	sum := sha256.Sum256(pdf)
	rs.pdf = pdf
	rs.etag = `"` + base64.RawURLEncoding.EncodeToString(sum[:12]) + `"`
	rs.fetched = time.Now()
	rs.fetchedOK = rs.fetched
	rs.mu.Unlock()

	if (oldSize+512)/1024 != (len(pdf)+512)/1024 && rs.onChange != nil {
		rs.onChange()
	}
	return nil
}

func (rs *resume) download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := rs.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, resumeMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > resumeMaxBytes {
		return nil, errors.New("resume too large")
	}
	if !bytes.HasPrefix(body, []byte("%PDF")) {
		return nil, errors.New("not a PDF")
	}
	return bytes.Clone(body), nil
}

// loop keeps the copy fresh until ctx is done.
func (rs *resume) loop(ctx context.Context) {
	rs.refresh(ctx)
	t := time.NewTicker(resumeTTL)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			rs.refresh(ctx)
		}
	}
}

func (rs *resume) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rs.mu.RLock()
	pdf, etag, url := rs.pdf, rs.etag, rs.url
	stale := time.Since(rs.fetched) > resumeTTL
	rs.mu.RUnlock()

	if stale {
		go rs.refresh(context.Background())
	}
	if len(pdf) == 0 {
		if url == "" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, url, http.StatusFound)
		return
	}

	h := w.Header()
	h.Set("Content-Type", "application/pdf")
	h.Set("Content-Disposition", `attachment; filename="`+resumeFilename+`"`)
	h.Set("Cache-Control", "public, max-age=3600")
	h.Set("ETag", etag)
	if m := r.Header.Get("If-None-Match"); m != "" && etagMatch(m, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Length", strconv.Itoa(len(pdf)))
	if r.Method != http.MethodHead {
		w.Write(pdf)
	}
}
