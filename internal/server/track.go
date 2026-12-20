package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/omareloui/portfolio/internal/analytics"
	"github.com/omareloui/portfolio/internal/i18n"
)

// visitorCookie identifies a browser across visits (first-party only). It
// is only set once the visitor accepts cookies.
const visitorCookie = "vid"

// consentCookie holds the cookie-banner choice, "yes" or "no". The page
// script sets it; until then hits are counted without a visitor id.
const consentCookie = "consent"

func consent(r *http.Request) string {
	if c, err := r.Cookie(consentCookie); err == nil {
		return c.Value
	}
	return ""
}

// forgetVisitor expires the visitor cookie (after a "no").
func (s *Server) forgetVisitor(w http.ResponseWriter, r *http.Request) {
	if _, err := r.Cookie(visitorCookie); err == nil {
		http.SetCookie(w, &http.Cookie{
			Name: visitorCookie, Value: "", Path: "/", MaxAge: -1,
			HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode,
		})
	}
}

// visitor returns the browser's visitor id, issuing one (isNew) when absent.
func (s *Server) visitor(w http.ResponseWriter, r *http.Request) (id string, isNew bool) {
	if c, err := r.Cookie(visitorCookie); err == nil && validVoter(c.Value) {
		return c.Value, false
	}
	b := make([]byte, 16)
	rand.Read(b)
	id = hex.EncodeToString(b)
	http.SetCookie(w, &http.Cookie{
		Name: visitorCookie, Value: id, Path: "/",
		MaxAge: 400 * 24 * 3600, HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode,
	})
	return id, true
}

// optedOut reports whether the browser asks not to be tracked (Global
// Privacy Control or Do Not Track), as promised on /privacy.
func optedOut(r *http.Request) bool {
	return r.Header.Get("Sec-GPC") == "1" || r.Header.Get("DNT") == "1"
}

// track records a hit of kind for r unless it comes from a bot, the admin
// or a browser that declined or opted out. Without a cookie choice yet, the
// hit is counted anonymously (no visitor id). path is the page (with its
// language prefix, if any).
func (s *Server) track(w http.ResponseWriter, r *http.Request, kind, path, target, referrer string) {
	choice := consent(r)
	if choice == "no" || optedOut(r) {
		s.forgetVisitor(w, r)
		return
	}
	agent := analytics.ParseUA(r.UserAgent())
	if agent.Bot || s.sessions.IsAdmin(r) {
		return
	}
	ip := s.clientIP(r)
	if !s.hitLimit.allow(ip) {
		return
	}
	lang, rest := i18n.FromPath(path)
	var vid string
	var isNew bool
	if choice == "yes" {
		vid, isNew = s.visitor(w, r)
	}
	country, city := s.cfg.Geo.Lookup(ip)
	s.analytics.Record(analytics.Hit{
		Kind: kind, Path: rest, Lang: string(lang), Target: target, Referrer: referrer,
		Visitor: vid, New: isNew, Country: country, City: city, Agent: agent,
	})
}

type hitEvent struct {
	Kind     string `json:"k"`
	Path     string `json:"p"`
	Referrer string `json:"r"`
	Target   string `json:"t"`
}

// handleHit takes the beacons the page script sends: a pageview on load
// and outbound link clicks. Unknown pages (404s) aren't tracked.
func (s *Server) handleHit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 2<<10)
	var e hitEvent
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if s.pages.get(e.Path) == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	switch e.Kind {
	case analytics.Pageview:
		s.track(w, r, e.Kind, e.Path, "", s.externalHost(r, e.Referrer))
	case analytics.Outbound:
		u, err := url.Parse(e.Target)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || s.ownHost(r, u.Host) || len(e.Target) > 512 {
			http.Error(w, "bad target", http.StatusBadRequest)
			return
		}
		u.Fragment = ""
		s.track(w, r, e.Kind, e.Path, u.String(), "")
	default:
		http.Error(w, "bad kind", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// externalHost reduces a referrer URL to its host ("google.com"), or ""
// for direct visits and the site's own pages.
func (s *Server) externalHost(r *http.Request, ref string) string {
	u, err := url.Parse(ref)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	if s.ownHost(r, host) {
		return ""
	}
	return host
}

// ownHost reports whether host (port optional) is this site.
func (s *Server) ownHost(r *http.Request, host string) bool {
	name := func(h string) string {
		if hh, _, err := net.SplitHostPort(h); err == nil {
			h = hh
		}
		return strings.TrimPrefix(strings.ToLower(h), "www.")
	}
	host = name(host)
	return host == name(r.Host) || host == "omareloui.com"
}

// tracked wraps h so each GET also records a hit of kind.
func (s *Server) tracked(kind string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip HEAD and the follow-up range requests of PDF viewers.
		if r.Method == http.MethodGet && r.Header.Get("Range") == "" {
			s.track(w, r, kind, r.URL.Path, "", s.externalHost(r, r.Referer()))
		}
		h.ServeHTTP(w, r)
	})
}

// handleForget clears the visitor cookie when someone declines cookies
// (it's HttpOnly, so the page script can't).
func (s *Server) handleForget(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	s.forgetVisitor(w, r)
	w.WriteHeader(http.StatusNoContent)
}
