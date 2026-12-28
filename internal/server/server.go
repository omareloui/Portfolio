// Package server wires the HTTP routes: cached pages, embedded assets, the
// guestbook, the resume proxy and the admin.
package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/a-h/templ"

	"github.com/omareloui/portfolio/internal/admin"
	"github.com/omareloui/portfolio/internal/analytics"
	"github.com/omareloui/portfolio/internal/assets"
	"github.com/omareloui/portfolio/internal/auth"
	"github.com/omareloui/portfolio/internal/content"
	"github.com/omareloui/portfolio/internal/db"
	"github.com/omareloui/portfolio/internal/geo"
	"github.com/omareloui/portfolio/internal/i18n"
	"github.com/omareloui/portfolio/internal/mail"
	"github.com/omareloui/portfolio/internal/uploads"
	"github.com/omareloui/portfolio/internal/view"
)

type Config struct {
	// TrustProxy uses the right-most X-Forwarded-For hop as the client IP.
	TrustProxy bool
	// SecureCookies marks cookies Secure (set when served over HTTPS).
	SecureCookies bool
	// AdminPasswordHash enables /admin when non-empty (argon2id, see `hashpw`).
	AdminPasswordHash string
	// Commit is the git commit the binary was built from, served by /health.
	Commit string
	// Uploads stores and serves images uploaded from the admin.
	Uploads *uploads.Store
	// Geo resolves visitor IPs to a location for analytics (optional).
	Geo *geo.DB
	// Mail sends the contact form and alerts (optional: without it the
	// contact form reports an error and alerts are skipped).
	Mail mail.Sender
}

type Server struct {
	cfg      Config
	db       *db.DB
	store    *content.Store
	assets   *assets.Server
	sessions *auth.Sessions
	pages    *pageCache
	resume   *resume

	heartLimit   *limiter
	hitLimit     *limiter
	contactLimit *limiter // per IP
	contactCap   *limiter // whole site, protects the SES quota
	notifier     *mail.Notifier
	analytics    *analytics.Recorder
	reloadCh     chan struct{}

	robots  []byte
	sitemap atomic.Pointer[[]byte] // rebuilt on content change
}

func New(cfg Config, database *db.DB, store *content.Store, as *assets.Server, sessions *auth.Sessions) *Server {
	s := &Server{
		cfg:          cfg,
		db:           database,
		store:        store,
		assets:       as,
		sessions:     sessions,
		heartLimit:   newLimiter(30, time.Minute, 10_000),
		hitLimit:     newLimiter(60, time.Minute, 10_000),
		contactLimit: newLimiter(contactsPerHour, time.Hour, 10_000),
		contactCap:   newLimiter(contactsPerHourAll, time.Hour, 1),
		analytics:    analytics.NewRecorder(database),
		reloadCh:     make(chan struct{}, 1),
	}
	if cfg.Mail != nil {
		s.notifier = mail.NewNotifier(cfg.Mail, func() string { return store.Get(i18n.EN).Settings.MailTo() })
	}
	s.pages = &pageCache{build: func(year int) (map[string]templ.Component, error) {
		return s.pageComponents(s.store.All(), year), nil
	}}
	s.resume = newResume(func() {
		if err := s.pages.rebuild(context.Background()); err != nil {
			slog.Error("rebuild pages", "err", err)
		}
	})
	s.robots = []byte("User-agent: *\nAllow: /\nDisallow: /admin\nDisallow: /a/\n\nSitemap: https://omareloui.com/sitemap.xml\n")
	store.OnChange(func(all content.Snapshots) {
		snap := all[i18n.EN]
		s.setSitemap(snap)
		s.resume.setURL(snap.Settings.ResumeURL)
		if err := s.pages.rebuild(context.Background()); err != nil {
			slog.Error("rebuild pages", "err", err)
		}
	})
	s.setSitemap(store.Get(i18n.EN))
	s.resume.setURL(store.Get(i18n.EN).Settings.ResumeURL)
	return s
}

// setSitemap lists every page in every language, each with its hreflang
// alternates.
func (s *Server) setSitemap(snap *content.Snapshot) {
	const site = "https://omareloui.com"
	paths := []string{"/"}
	if !snap.Settings.PersonalDisabled {
		paths = append(paths, "/personal")
	}
	if snap.Settings.Shown("guestbook") {
		paths = append(paths, "/guestbook")
	}
	paths = append(paths, "/privacy")

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">
`)
	langs := snap.Settings.Langs
	for _, p := range paths {
		for _, l := range langs {
			b.WriteString("<url><loc>" + site + l.Href(p) + "</loc>")
			for _, alt := range langs {
				b.WriteString(`<xhtml:link rel="alternate" hreflang="` + alt.HTMLLang() + `" href="` + site + alt.Href(p) + `"/>`)
			}
			b.WriteString("</url>\n")
		}
	}
	b.WriteString("</urlset>\n")
	body := []byte(b.String())
	s.sitemap.Store(&body)
}

// Start renders the pages and runs background loops until ctx is done.
func (s *Server) Start(ctx context.Context) error {
	if err := s.pages.rebuild(ctx); err != nil {
		return err
	}
	go s.resume.loop(ctx)
	go s.reloadLoop(ctx)
	go s.analytics.Run(ctx)
	go analytics.RunMaintenance(ctx, s.db)
	go s.cfg.Geo.Loop(ctx)
	if s.notifier != nil {
		go s.notifier.Run(ctx)
	}
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s.heartLimit.sweep()
				s.hitLimit.sweep()
				s.contactLimit.sweep()
			}
		}
	}()
	return nil
}

func (s *Server) reloadLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.reloadCh:
		}
		select { // debounce
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
		if err := s.store.Reload(ctx); err != nil {
			slog.Error("debounced reload", "err", err)
		}
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// English at /, the others under /es, /ar (trailing slashes redirect
	// via fallback).
	// Health check (deploys and the pantheon status page): up, and which
	// commit is served.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "commit": s.cfg.Commit})
	})

	mux.HandleFunc("GET /{$}", s.page("/"))
	for _, l := range i18n.All {
		if l != i18n.EN {
			mux.HandleFunc("GET "+l.Prefix(), s.page(l.Href("/")))
		}
		mux.HandleFunc("GET "+l.Href("/personal"), s.page(l.Href("/personal")))
		mux.HandleFunc("GET "+l.Href("/guestbook"), s.page(l.Href("/guestbook")))
		mux.HandleFunc("GET "+l.Href("/privacy"), s.page(l.Href("/privacy")))
	}
	mux.Handle("POST /contact", s.unlessHidden("contact", s.unlessHidden("contact_form", http.HandlerFunc(s.handleContact))))
	mux.Handle("GET /contact/token", s.unlessHidden("contact", s.unlessHidden("contact_form", http.HandlerFunc(s.handleContactToken))))
	mux.Handle("POST /guestbook", s.unlessHidden("guestbook", http.HandlerFunc(s.handleSign)))
	mux.Handle("GET /guestbook/hearts", s.unlessHidden("guestbook", http.HandlerFunc(s.handleHearts)))
	mux.Handle("POST /guestbook/{id}/heart", s.unlessHidden("guestbook", http.HandlerFunc(s.handleHeart)))

	// The old static site served /resume/ and /cv/ and 301'd the bare paths
	// there; browsers cache that redirect, so serve the slash forms directly
	// (redirecting back would loop).
	resume := s.unlessHidden("resume", s.tracked(analytics.Resume, s.resume))
	for _, p := range []string{"/resume", "/resume/{$}", "/cv", "/cv/{$}"} {
		mux.Handle("GET "+p, resume)
	}
	mux.HandleFunc("POST /a/e", s.handleHit)
	mux.HandleFunc("POST /a/forget", s.handleForget)

	mux.HandleFunc("GET /robots.txt", s.static("text/plain; charset=utf-8", s.robots))
	mux.HandleFunc("GET /sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		s.static("application/xml", *s.sitemap.Load())(w, r)
	})

	if s.cfg.Uploads != nil {
		mux.Handle("GET "+uploads.Prefix, s.cfg.Uploads)
	}

	if s.cfg.AdminPasswordHash != "" {
		a := admin.New(admin.Config{
			DB: s.db, Store: s.store, Sessions: s.sessions, PasswordHash: s.cfg.AdminPasswordHash,
			CSS: s.assets.Manifest["main.css"], JS: s.assets.Manifest["admin.js"], ClientIP: s.clientIP,
			OnError: s.serverError, Resume: s.resume, Uploads: s.cfg.Uploads,
			Notify: s.adminAlert,
		})
		for _, pat := range []string{"GET /admin", "GET /admin/", "POST /admin/"} {
			mux.Handle(pat, a)
		}
	}

	mux.HandleFunc("GET /", s.fallback)

	// Rejects cross-site POSTs using Sec-Fetch-Site / Origin (stdlib CSRF guard).
	csrf := http.NewCrossOriginProtection()
	return s.recoverer(securityHeaders(csrf.Handler(mux)))
}

func (s *Server) page(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := s.pages.get(path)
		if p == nil {
			if s.pages.ready() { // page turned off from the admin
				if s.redirectDisabledLang(w, r) {
					return
				}
				s.notFound(w, r)
				return
			}
			http.Error(w, "warming up", http.StatusServiceUnavailable)
			return
		}
		p.serve(w, r)
	}
}

// unlessHidden serves h only while tile is shown; a tile hidden from the
// admin takes its endpoints offline with it.
func (s *Server) unlessHidden(tile string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.store.Get(i18n.EN).Settings.Shown(tile) {
			s.notFound(w, r)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func (s *Server) static(ctype string, body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(body)
	}
}

// fallback serves embedded files, or the 404 page.
func (s *Server) fallback(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if s.assets.Has(p) {
		s.assets.Serve(w, r, p)
		return
	}
	// Trailing-slash variants of real pages → canonical URL.
	if trimmed := strings.TrimSuffix(p, "/"); trimmed != p && s.pages.get(trimmed) != nil {
		http.Redirect(w, r, trimmed, http.StatusMovedPermanently)
		return
	}
	if s.redirectDisabledLang(w, r) {
		return
	}
	s.notFound(w, r)
}

// lang returns l when it's served, English otherwise.
func (s *Server) lang(l i18n.Lang) i18n.Lang {
	if s.store.Get(i18n.EN).Settings.LangEnabled(l) {
		return l
	}
	return i18n.EN
}

// redirectDisabledLang sends requests for a language turned off in the
// admin to the English page (temporarily, so it can come back).
func (s *Server) redirectDisabledLang(w http.ResponseWriter, r *http.Request) bool {
	l, rest := i18n.FromPath(r.URL.Path)
	if s.lang(l) == l {
		return false
	}
	target := rest
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusFound)
	return true
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	lang, rest := i18n.FromPath(r.URL.Path)
	lang = s.lang(lang)
	snap := s.store.Get(lang)
	var q view.Quote
	if snap.QuoteCount > 0 {
		if row, err := s.db.RQ.QuoteAt(r.Context(), rand.Int64N(snap.QuoteCount)); err == nil {
			q = view.Quote{Text: row.Text, Author: row.Author}
		}
	}
	page := view.Page{
		Lang: lang, Title: snap.T("notfound.title"), Path: rest, NoIndex: true, ScrollTop: true,
		CSS: s.assets.Manifest["main.css"], JS: s.assets.Manifest["main.js"], Year: time.Now().Year(),
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	if r.Method == http.MethodHead {
		return
	}
	if err := view.NotFound(page, snap, q).Render(r.Context(), w); err != nil {
		slog.Error("render 404", "err", err)
	}
}

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	http.Error(w, "Something broke on my end. Sorry!", http.StatusInternalServerError)
}

func (s *Server) clientIP(r *http.Request) string {
	if s.cfg.TrustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
		if xr := r.Header.Get("X-Real-Ip"); xr != "" {
			return xr
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), interest-cohort=()")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				slog.Error("panic", "path", r.URL.Path, "panic", v)
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
