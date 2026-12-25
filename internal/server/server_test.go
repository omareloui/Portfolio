package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/omareloui/portfolio/internal/admin"
	"github.com/omareloui/portfolio/internal/assets"
	"github.com/omareloui/portfolio/internal/auth"
	"github.com/omareloui/portfolio/internal/content"
	"github.com/omareloui/portfolio/internal/db"
	"github.com/omareloui/portfolio/internal/i18n"
	"github.com/omareloui/portfolio/internal/uploads"
)

const testPassword = "correct-horse-battery"

type env struct {
	t       *testing.T
	srv     *Server
	ts      *httptest.Server
	db      *db.DB
	uploads *uploads.Store
}

// signToken is a guestbook form token from a page loaded a minute ago.
func (e *env) signToken() string { return e.srv.signToken(time.Now().Add(-time.Minute)) }

func newEnv(t *testing.T, resumeURL string) *env {
	t.Helper()
	return newEnvWith(t, resumeURL, nil)
}

// newEnvWith lets a test adjust the server Config (e.g. set Mail).
func newEnvWith(t *testing.T, resumeURL string, tweak func(*Config)) *env {
	t.Helper()
	ctx := context.Background()

	d, err := db.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	// Don't reach out to Google from tests.
	if _, err := d.W.Exec(`UPDATE settings SET value = ? WHERE key = 'resume_url'`, resumeURL); err != nil {
		t.Fatal(err)
	}

	store, err := content.NewStore(ctx, d.RQ)
	if err != nil {
		t.Fatal(err)
	}
	as, err := assets.New()
	if err != nil {
		t.Fatal(err)
	}
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	up, err := uploads.New(filepath.Join(t.TempDir(), "uploads"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{AdminPasswordHash: hash, Commit: "test-sha", Uploads: up}
	if tweak != nil {
		tweak(&cfg)
	}
	s := New(cfg, d, store, as, auth.NewSessions([]byte("0123456789abcdef0123456789abcdef"), false))
	if s.notifier != nil {
		go s.notifier.Run(t.Context())
	}
	if err := s.pages.rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return &env{t: t, srv: s, ts: ts, db: d, uploads: up}
}

// client follows no redirects, keeps cookies, and sends a same-origin Origin.
func (e *env) client() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func (e *env) do(c *http.Client, method, path string, form url.Values, hdr map[string]string) (*http.Response, string) {
	e.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, _ := http.NewRequest(method, e.ts.URL+path, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("Origin", e.ts.URL)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	res, err := c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, string(b)
}

func TestHealthServesTheCommit(t *testing.T) {
	e := newEnv(t, "")
	res, body := e.do(e.client(), "GET", "/health", nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	var h struct{ Status, Commit string }
	if err := json.Unmarshal([]byte(body), &h); err != nil || h.Status != "ok" || h.Commit != "test-sha" {
		t.Fatalf("body %q (err %v)", body, err)
	}
}

func TestPages(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()

	for _, p := range []string{"/", "/personal", "/guestbook"} {
		res, body := e.do(c, "GET", p, nil, nil)
		if res.StatusCode != 200 {
			t.Fatalf("%s: status %d", p, res.StatusCode)
		}
		if !strings.Contains(body, `<span class="nav__name" data-scramble dir="ltr">omareloui</span>`) {
			t.Errorf("%s: header should say omareloui", p)
		}
	}

	_, home := e.do(c, "GET", "/", nil, nil)
	for _, want := range []string{"Alsun Yearbook", "Orange Cyberdefense", "Settling in as Senior Associate SWE at", "Africa/Cairo"} {
		if !strings.Contains(home, want) {
			t.Errorf("home missing %q", want)
		}
	}
	if strings.Contains(home, "Illustrator") {
		t.Error("hidden tech group (workspace) leaked onto the home page")
	}

	// Encodings + conditional GET
	res, _ := e.do(c, "GET", "/", nil, map[string]string{"Accept-Encoding": "br"})
	if res.Header.Get("Content-Encoding") != "br" {
		t.Fatalf("want br, got %q", res.Header.Get("Content-Encoding"))
	}
	etag := res.Header.Get("ETag")
	res, _ = e.do(c, "GET", "/", nil, map[string]string{"Accept-Encoding": "br", "If-None-Match": etag})
	if res.StatusCode != http.StatusNotModified {
		t.Fatalf("want 304, got %d", res.StatusCode)
	}
}

func TestI18nPages(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()

	cases := []struct {
		path, lang, dir string
		want            []string
	}{
		{"/", "en", "ltr", []string{"Where I&#39;ve worked", "Oct 2026", `hreflang="es" href="https://omareloui.com/es"`}},
		{"/es", "es", "ltr", []string{"Dónde he trabajado", "oct 2026", "Desarrollador back-end", `<link rel="canonical" href="https://omareloui.com/es">`, `href="/es/guestbook"`}},
		{"/ar", "ar-EG", "rtl", []string{"اشتغلت فين", "أكتوبر 2026", "مطوّر باك إند", "القاهرة", "IBM+Plex+Sans+Arabic"}},
		{"/es/personal", "es", "ltr", []string{"Fuera del trabajo | Omar Eloui", "Hecho"}},
		{"/ar/personal", "ar-EG", "rtl", []string{"خلصت", "لغتي الأم"}},
		{"/ar/guestbook", "ar-EG", "rtl", []string{"سيب رسالة", `name="lang" value="ar"`}},
	}
	for _, tc := range cases {
		res, body := e.do(c, "GET", tc.path, nil, nil)
		if res.StatusCode != 200 {
			t.Fatalf("%s: status %d", tc.path, res.StatusCode)
		}
		if !strings.Contains(body, `<html lang="`+tc.lang+`" dir="`+tc.dir+`"`) {
			t.Errorf("%s: wrong lang/dir", tc.path)
		}
		for _, w := range tc.want {
			if !strings.Contains(body, w) {
				t.Errorf("%s: missing %q", tc.path, w)
			}
		}
	}

	// Trailing slash → canonical, unknown localized path → localized 404.
	if res, _ := e.do(c, "GET", "/es/", nil, nil); res.StatusCode != http.StatusMovedPermanently || res.Header.Get("Location") != "/es" {
		t.Errorf("/es/: %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	if res, body := e.do(c, "GET", "/ar/nope", nil, nil); res.StatusCode != 404 || !strings.Contains(body, "تاهت") {
		t.Errorf("/ar/nope: %d", res.StatusCode)
	}

	if _, sm := e.do(c, "GET", "/sitemap.xml", nil, nil); !strings.Contains(sm, "<loc>https://omareloui.com/ar/guestbook</loc>") {
		t.Error("sitemap missing localized pages")
	}

	// A guestbook error from the Arabic page comes back in Arabic, to /ar.
	res, _ := e.do(c, "POST", "/guestbook", url.Values{"lang": {"ar"}, "name": {""}, "message": {""}}, nil)
	loc, _ := url.Parse(res.Header.Get("Location"))
	if loc.Path != "/ar/guestbook" || loc.Query().Get("error") != "اسم ورسالة الاتنين لو سمحت." {
		t.Errorf("ar guestbook error: %s", res.Header.Get("Location"))
	}
	res, _ = e.do(c, "POST", "/guestbook", url.Values{"lang": {"es"}, "name": {"Ana"}, "message": {"¡Hola!"}, "t": {e.signToken()}}, nil)
	if !strings.HasPrefix(res.Header.Get("Location"), "/es/guestbook?signed=1") {
		t.Errorf("es sign: %s", res.Header.Get("Location"))
	}
}

func TestAdminTranslations(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)

	// Only English is required; an empty translation falls back to it.
	res, _ := e.do(c, "POST", "/admin/routine/1", url.Values{"pos": {"1"}, "time": {"07:30"}, "what": {"Tea"}, "what_es": {""}, "what_ar": {"شاي"}}, nil)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save: %d", res.StatusCode)
	}
	if _, p := e.do(c, "GET", "/ar/personal", nil, nil); !strings.Contains(p, "شاي") {
		t.Error("arabic translation not shown")
	}
	if _, p := e.do(c, "GET", "/es/personal", nil, nil); !strings.Contains(p, "Tea") {
		t.Error("missing spanish should fall back to english")
	}
	if _, list := e.do(c, "GET", "/admin/routine", nil, nil); !strings.Contains(list, "ES —") {
		t.Error("list should flag the missing translation")
	}

	// Work dates are months.
	res, _ = e.do(c, "POST", "/admin/work/1", url.Values{"pos": {"1"}, "company": {"PwC"}, "title": {"x"}, "from_date": {"Oct 2026"}}, nil)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("non-month date accepted: %d", res.StatusCode)
	}

	// Site text is editable per language, keyed by name, and can't be deleted.
	if _, page := e.do(c, "GET", "/admin/ui/work.heading", nil, nil); !strings.Contains(page, `name="value_ar"`) {
		t.Fatal("site text edit page missing language inputs")
	}
	res, _ = e.do(c, "POST", "/admin/ui/work.heading", url.Values{"value": {"Jobs"}, "value_es": {"Trabajos"}, "value_ar": {""}}, nil)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save ui text: %d", res.StatusCode)
	}
	if _, home := e.do(c, "GET", "/es", nil, nil); !strings.Contains(home, "Trabajos") {
		t.Error("spanish ui text not shown")
	}
	if _, home := e.do(c, "GET", "/ar", nil, nil); !strings.Contains(home, "Jobs") {
		t.Error("empty arabic ui text should fall back to english")
	}
	if res, _ := e.do(c, "POST", "/admin/ui/work.heading/delete", url.Values{"confirm": {"yes"}}, nil); res.StatusCode != 404 {
		t.Errorf("site text delete: %d", res.StatusCode)
	}

	// Translated settings.
	form := url.Values{}
	rows, _ := e.db.RQ.ListSettings(context.Background())
	for _, kv := range rows {
		form.Set(kv.Key, kv.Value)
	}
	form.Set("city_es", "El Cairo")
	form.Set("city_ar", "")
	if res, _ := e.do(c, "POST", "/admin/settings", form, nil); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("settings: %s", res.Header.Get("Location"))
	}
	if _, home := e.do(c, "GET", "/es", nil, nil); !strings.Contains(home, "En El Cairo") {
		t.Error("spanish city not shown")
	}
	if _, home := e.do(c, "GET", "/ar", nil, nil); !strings.Contains(home, "في Cairo") {
		t.Error("empty arabic city should fall back to english")
	}
}

func TestRemovedAndMissingRoutes(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	for _, p := range []string{"/posts", "/posts/anything", "/does-not-exist"} {
		res, body := e.do(c, "GET", p, nil, nil)
		if res.StatusCode != 404 {
			t.Errorf("%s: want 404, got %d", p, res.StatusCode)
		}
		if !strings.Contains(body, "wandered off") {
			t.Errorf("%s: want the 404 page", p)
		}
	}
	if res, _ := e.do(c, "GET", "/personal/", nil, nil); res.StatusCode != 301 {
		t.Errorf("trailing slash: want 301, got %d", res.StatusCode)
	}
}

func TestStaticAssets(t *testing.T) {
	e := newEnv(t, "")
	css := e.srv.assets.Manifest["main.css"]
	if css == "" {
		t.Skip("assets not built; run go generate ./...")
	}
	res, body := e.do(e.client(), "GET", css, nil, map[string]string{"Accept-Encoding": "gzip"})
	if res.StatusCode != 200 || res.Header.Get("Content-Encoding") != "gzip" || len(body) == 0 {
		t.Fatalf("css: %d %q", res.StatusCode, res.Header.Get("Content-Encoding"))
	}
	if !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Error("hashed assets should be immutable")
	}
	if res, _ := e.do(e.client(), "GET", "/quotes.json", nil, nil); res.StatusCode != 404 {
		t.Error("quotes.json should no longer ship")
	}
}

func TestGuestbookSign(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()

	sign := func(name, msg, honeypot string) string {
		res, _ := e.do(c, "POST", "/guestbook", url.Values{"name": {name}, "message": {msg}, "website": {honeypot}, "t": {e.signToken()}}, nil)
		if res.StatusCode != http.StatusSeeOther {
			t.Fatalf("sign: status %d", res.StatusCode)
		}
		return res.Header.Get("Location")
	}

	if loc := sign("Ada", "Hello <b>there</b>!", ""); !strings.Contains(loc, "signed=1#note-") {
		t.Fatalf("valid sign redirected to %q", loc)
	}
	_, page := e.do(c, "GET", "/guestbook", nil, nil)
	if !strings.Contains(page, "Hello &lt;b&gt;there&lt;/b&gt;!") {
		t.Error("new note missing or not escaped")
	}

	sign("Bot", "buy stuff", "http://spam")
	if _, page := e.do(c, "GET", "/guestbook", nil, nil); strings.Contains(page, "buy stuff") {
		t.Error("honeypot entry was saved")
	}

	if loc := sign("x", strings.Repeat("a", 281), ""); !strings.Contains(loc, "error=") {
		t.Error("over-long message accepted")
	}
	for _, m := range []string{"see https://a.example", "www.spam.example", "go to spam://x"} {
		if loc := sign("x", m, ""); !strings.Contains(loc, "error=") {
			t.Errorf("link accepted: %q", m)
		}
	}
	if loc := sign("", "hi", ""); !strings.Contains(loc, "error=") {
		t.Error("empty name accepted")
	}

	// 1 already signed from this IP; 2 more allowed, then blocked.
	sign("A", "two", "")
	sign("A", "three", "")
	if loc := sign("A", "four", ""); !strings.Contains(loc, "error=") {
		t.Error("rate limit not enforced")
	}
}

func TestGuestbookSignToken(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	post := func(tok string) string {
		res, _ := e.do(c, "POST", "/guestbook", url.Values{"name": {"Bot"}, "message": {"hi " + tok}, "t": {tok}}, nil)
		return res.Header.Get("Location")
	}

	// The token comes back with the heart counts the page fetches on load.
	_, b := e.do(c, "GET", "/guestbook/hearts", nil, nil)
	var st heartState
	if err := json.Unmarshal([]byte(b), &st); err != nil || st.Token == "" {
		t.Fatalf("no token in hearts: %s", b)
	}
	// Sent right away: looks signed, but nothing is saved.
	if loc := post(st.Token); !strings.Contains(loc, "signed=1") || strings.Contains(loc, "#note-") {
		t.Errorf("instant send: %q", loc)
	}
	for _, tok := range []string{"", "123.abc", e.srv.signToken(time.Now().Add(-48 * time.Hour))} {
		if loc := post(tok); !strings.Contains(loc, "error=") {
			t.Errorf("token %q accepted: %q", tok, loc)
		}
	}
	if _, page := e.do(c, "GET", "/guestbook", nil, nil); strings.Contains(page, "Bot") {
		t.Error("bot note saved")
	}
	if loc := post(e.signToken()); !strings.Contains(loc, "#note-") {
		t.Errorf("valid token rejected: %q", loc)
	}
}

func TestCrossSitePostRejected(t *testing.T) {
	e := newEnv(t, "")
	res, _ := e.do(e.client(), "POST", "/guestbook", url.Values{"name": {"x"}, "message": {"y"}},
		map[string]string{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site"})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("want 403, got %d", res.StatusCode)
	}
}

func TestHearts(t *testing.T) {
	e := newEnv(t, "")
	alice, bob := e.client(), e.client()
	json := map[string]string{"Accept": "application/json"}

	_, b := e.do(alice, "POST", "/guestbook/1/heart", nil, json)
	if !strings.Contains(b, `"count":1`) || !strings.Contains(b, `"mine":true`) {
		t.Fatalf("first heart: %s", b)
	}
	_, b = e.do(bob, "POST", "/guestbook/1/heart", nil, json)
	if !strings.Contains(b, `"count":2`) {
		t.Fatalf("second voter: %s", b)
	}
	_, b = e.do(alice, "POST", "/guestbook/1/heart", nil, json) // toggle off
	if !strings.Contains(b, `"count":1`) || !strings.Contains(b, `"mine":false`) {
		t.Fatalf("un-heart: %s", b)
	}
	_, b = e.do(bob, "GET", "/guestbook/hearts", nil, nil)
	if !strings.Contains(b, `"mine":[1]`) || !strings.Contains(b, `"1":1`) {
		t.Fatalf("state: %s", b)
	}
	if res, _ := e.do(alice, "POST", "/guestbook/999/heart", nil, json); res.StatusCode != 404 {
		t.Errorf("missing note: want 404, got %d", res.StatusCode)
	}

	// The admin's heart is the owner badge, not a vote.
	admin := e.client()
	e.do(admin, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)
	_, b = e.do(admin, "POST", "/guestbook/1/heart", nil, json)
	if !strings.Contains(b, `"owner":true`) || !strings.Contains(b, `"count":1`) {
		t.Fatalf("owner heart: %s", b)
	}
}

func TestAdmin(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()

	if res, _ := e.do(c, "GET", "/admin/projects", nil, nil); res.Header.Get("Location") != "/admin/login" {
		t.Fatal("unauthenticated admin should redirect to login")
	}
	if res, _ := e.do(c, "POST", "/admin/now/1", url.Values{"pos": {"1"}, "text": {"hacked"}}, nil); res.Header.Get("Location") != "/admin/login" {
		t.Fatal("unauthenticated write should be refused")
	}

	res, _ := e.do(c, "POST", "/admin/login", url.Values{"password": {"wrong"}}, nil)
	if !strings.Contains(res.Header.Get("Location"), "err=") {
		t.Fatal("wrong password accepted")
	}
	res, _ = e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)
	if res.Header.Get("Location") != "/admin" {
		t.Fatalf("login failed: %v", res.Header.Get("Location"))
	}
	if res, _ := e.do(c, "GET", "/admin", nil, nil); res.StatusCode != 200 {
		t.Fatalf("dashboard: %d", res.StatusCode)
	}

	// An edit shows up on the cached public page immediately.
	res, _ = e.do(c, "POST", "/admin/now/2", url.Values{"pos": {"2"}, "text": {"Porting the site to Go."}}, nil)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save: %d", res.StatusCode)
	}
	if _, home := e.do(c, "GET", "/", nil, nil); !strings.Contains(home, "Porting the site to Go.") {
		t.Error("edit not reflected on the home page")
	}

	// Invalid input re-renders the form with what was typed.
	res, body := e.do(c, "POST", "/admin/projects/new", url.Values{"pos": {"1"}, "title": {"Keep me"}, "tone": {"red;}*{x"}}, nil)
	if res.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, `value="Keep me"`) {
		t.Errorf("validation: %d", res.StatusCode)
	}

	// Hiding a guestbook note removes it from the page.
	e.do(c, "POST", "/admin/guestbook/1", url.Values{
		"name": {"Omar"}, "message": {"First!"}, "tone": {"#e8643c"}, "hearts": {"0"},
		"hidden": {"1"}, "created_at": {"2026-12-18T00:00:00Z"},
	}, nil)
	if _, gb := e.do(c, "GET", "/guestbook", nil, nil); strings.Contains(gb, "note-1") {
		t.Error("hidden note still shown")
	}

	// created_at must be a real date; date-only input is normalized to UTC.
	gbEdit := func(createdAt string) *http.Response {
		res, _ := e.do(c, "POST", "/admin/guestbook/1", url.Values{
			"name": {"Omar"}, "message": {"First!"}, "tone": {"#e8643c"}, "hearts": {"0"},
			"created_at": {createdAt},
		}, nil)
		return res
	}
	if res := gbEdit("yesterday"); res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("bad created_at: %d", res.StatusCode)
	}
	if res := gbEdit("2026-12-01"); res.StatusCode != http.StatusSeeOther {
		t.Errorf("date-only created_at: %d", res.StatusCode)
	}
	var createdAt string
	if err := e.srv.db.R.QueryRow("SELECT created_at FROM guestbook WHERE id = 1").Scan(&createdAt); err != nil || createdAt != "2026-12-01T00:00:00Z" {
		t.Errorf("created_at stored as %q (%v)", createdAt, err)
	}

	// Settings validate the time zone by name, not position.
	settings := url.Values{}
	for _, f := range admin.SettingKeys {
		settings.Set(f.Col, "x")
	}
	settings.Set("resume_url", "")
	settings.Set("now_updated", "2026-12")
	settings.Set("time_zone", "Mars/Olympus")
	if res, _ := e.do(c, "POST", "/admin/settings", settings, nil); !strings.Contains(res.Header.Get("Location"), "err=") {
		t.Errorf("bad time zone accepted: %s", res.Header.Get("Location"))
	}

	// Delete needs the confirm step.
	countNow := func() (n int) {
		e.srv.db.R.QueryRow("SELECT count(*) FROM now_lines").Scan(&n)
		return n
	}
	before := countNow()
	e.do(c, "POST", "/admin/now/1/delete", nil, nil)
	if countNow() != before {
		t.Error("delete without confirm removed the row")
	}
	e.do(c, "POST", "/admin/now/1/delete", url.Values{"confirm": {"yes"}}, nil)
	if countNow() != before-1 {
		t.Error("confirmed delete did not remove the row")
	}

	if res, _ := e.do(c, "GET", "/admin/nope", nil, nil); res.StatusCode != 404 {
		t.Errorf("unknown resource: %d", res.StatusCode)
	}
}

func TestPersonalMedia(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()

	// Fresh seed: no photos or favourites yet, so placeholders show, and the
	// leather card no longer links to Instagram.
	_, p := e.do(c, "GET", "/personal", nil, nil)
	for _, want := range []string{"photo soon", "Still picking these", `role="tablist"`, `id="shelf-movie"`, `id="shelf-book"`, "links.omareloui.com/voyager?s=portfolio"} {
		if !strings.Contains(p, want) {
			t.Errorf("fresh /personal missing %q", want)
		}
	}
	if !strings.Contains(p, `class="gallery"`) {
		t.Error("/personal has no gallery for its photos")
	}
	if strings.Contains(p, "odin-ig") {
		t.Error("leather card still links to Instagram")
	}

	if res, _ := e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil); res.Header.Get("Location") != "/admin" {
		t.Fatal("login failed")
	}
	res, _ := e.do(c, "POST", "/admin/hobbies/1", url.Values{
		"pos": {"1"}, "title": {"Leatherwork"}, "tone": {"#b07a4a"},
		"images": {"/images/hobbies/leather/01.webp\n\n/images/hobbies/leather/02.webp"},
	}, nil)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save hobby: %d", res.StatusCode)
	}
	res, _ = e.do(c, "POST", "/admin/shelf/new", url.Values{
		"pos": {"1"}, "kind": {"book"}, "title": {"Dune"}, "title_ar": {"كثيب"}, "creator": {"Frank Herbert"}, "year": {"1965"},
	}, nil)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("save favourite: %d", res.StatusCode)
	}
	if res, _ := e.do(c, "POST", "/admin/shelf/new", url.Values{"pos": {"1"}, "kind": {"podcast"}, "title": {"x"}}, nil); res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("bad shelf kind accepted: %d", res.StatusCode)
	}

	_, p = e.do(c, "GET", "/personal", nil, nil)
	for _, want := range []string{
		`data-images-srcs="/images/hobbies/leather/01.webp,/images/hobbies/leather/02.webp"`,
		"Dune", "Frank Herbert · 1965",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("/personal missing %q", want)
		}
	}
	if _, p := e.do(c, "GET", "/ar/personal", nil, nil); !strings.Contains(p, "كثيب") {
		t.Error("arabic favourite title not shown")
	}
}

func TestPersonalDisabled(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	if res, _ := e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil); res.Header.Get("Location") != "/admin" {
		t.Fatal("login failed")
	}

	// Post the settings form as-is, with the checkbox on or off.
	setDisabled := func(on bool) {
		t.Helper()
		form := url.Values{}
		rows, err := e.db.RQ.ListSettings(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		for _, kv := range rows {
			form.Set(kv.Key, kv.Value)
		}
		form.Del("personal_disabled")
		if on {
			form.Set("personal_disabled", "1")
		}
		res, _ := e.do(c, "POST", "/admin/visibility", form, nil)
		if loc := res.Header.Get("Location"); !strings.Contains(loc, "ok=") {
			t.Fatalf("save settings: %d %s", res.StatusCode, loc)
		}
	}

	setDisabled(true)
	for _, p := range []string{"/personal", "/personal/"} {
		res, body := e.do(c, "GET", p, nil, nil)
		if res.StatusCode != 404 || !strings.Contains(body, "wandered off") {
			t.Errorf("%s: want 404 page, got %d", p, res.StatusCode)
		}
	}
	if _, home := e.do(c, "GET", "/", nil, nil); strings.Contains(home, `href="/personal"`) {
		t.Error("home still links to /personal")
	}
	if _, sm := e.do(c, "GET", "/sitemap.xml", nil, nil); strings.Contains(sm, "/personal") {
		t.Error("sitemap still lists /personal")
	}
	if res, _ := e.do(c, "GET", "/es/personal", nil, nil); res.StatusCode != 404 {
		t.Errorf("/es/personal: want 404, got %d", res.StatusCode)
	}
	if _, home := e.do(c, "GET", "/ar", nil, nil); strings.Contains(home, `href="/ar/personal"`) {
		t.Error("/ar still links to /ar/personal")
	}

	setDisabled(false)
	if res, _ := e.do(c, "GET", "/personal", nil, nil); res.StatusCode != 200 {
		t.Errorf("re-enabled /personal: %d", res.StatusCode)
	}
	if _, home := e.do(c, "GET", "/", nil, nil); !strings.Contains(home, `href="/personal"`) {
		t.Error("home lost its /personal link after re-enabling")
	}
	if _, sm := e.do(c, "GET", "/sitemap.xml", nil, nil); !strings.Contains(sm, "/personal") {
		t.Error("sitemap lost /personal after re-enabling")
	}
}

// setVisibility posts the admin visibility form with exactly the given
// settings keys ticked.
func setVisibility(t *testing.T, e *env, c *http.Client, on ...string) {
	t.Helper()
	form := url.Values{}
	for _, k := range on {
		form.Set(k, "1")
	}
	res, _ := e.do(c, "POST", "/admin/visibility", form, nil)
	if loc := res.Header.Get("Location"); !strings.Contains(loc, "ok=") {
		t.Fatalf("save visibility: %d %s", res.StatusCode, loc)
	}
}

func TestTilesHidden(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	if res, _ := e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil); res.Header.Get("Location") != "/admin" {
		t.Fatal("login failed")
	}
	if res, body := e.do(c, "GET", "/admin/visibility", nil, nil); res.StatusCode != 200 || !strings.Contains(body, "hide_guestbook") {
		t.Fatalf("visibility page: %d", res.StatusCode)
	}

	setVisibility(t, e, c, "hide_guestbook", "hide_resume", "hide_plans", "hide_counters")
	for _, p := range []string{"/guestbook", "/es/guestbook", "/resume", "/cv"} {
		if res, _ := e.do(c, "GET", p, nil, nil); res.StatusCode != 404 {
			t.Errorf("%s: want 404, got %d", p, res.StatusCode)
		}
	}
	if res, _ := e.do(c, "POST", "/guestbook", url.Values{"name": {"x"}, "message": {"hello there"}}, nil); res.StatusCode != 404 {
		t.Errorf("sign hidden guestbook: want 404, got %d", res.StatusCode)
	}
	for _, p := range []string{"/", "/personal", "/privacy"} {
		_, body := e.do(c, "GET", p, nil, nil)
		if strings.Contains(body, `href="/guestbook"`) {
			t.Errorf("%s still links to /guestbook", p)
		}
		if strings.Contains(body, `href="/resume"`) {
			t.Errorf("%s still links to /resume", p)
		}
	}
	_, personal := e.do(c, "GET", "/personal", nil, nil)
	if strings.Contains(personal, `class="plans"`) || strings.Contains(personal, "counter__value") {
		t.Error("/personal still shows plans or numbers")
	}
	if _, sm := e.do(c, "GET", "/sitemap.xml", nil, nil); strings.Contains(sm, "/guestbook") {
		t.Error("sitemap still lists /guestbook")
	}

	setVisibility(t, e, c)
	if res, _ := e.do(c, "GET", "/guestbook", nil, nil); res.StatusCode != 200 {
		t.Errorf("re-shown /guestbook: %d", res.StatusCode)
	}
	_, home := e.do(c, "GET", "/", nil, nil)
	if !strings.Contains(home, `href="/guestbook"`) || !strings.Contains(home, `href="/resume"`) {
		t.Error("home lost its guestbook/resume links after re-showing")
	}
	_, personal = e.do(c, "GET", "/personal", nil, nil)
	if !strings.Contains(personal, `class="plans"`) {
		t.Error("/personal lost plans after re-showing")
	}
}

func TestRowHidden(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	if res, _ := e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil); res.Header.Get("Location") != "/admin" {
		t.Fatal("login failed")
	}
	ctx := context.Background()
	projects, err := e.db.RQ.ListProjects(ctx)
	if err != nil || len(projects) == 0 {
		t.Fatalf("seed projects: %v", err)
	}
	pr := projects[0]
	if _, home := e.do(c, "GET", "/", nil, nil); !strings.Contains(home, pr.Title) {
		t.Fatalf("home misses project %q before hiding", pr.Title)
	}
	if _, err := e.db.W.ExecContext(ctx, "UPDATE projects SET hidden = 1 WHERE id = ?", pr.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.srv.store.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if _, home := e.do(c, "GET", "/", nil, nil); strings.Contains(home, pr.Title) {
		t.Errorf("home still shows hidden project %q", pr.Title)
	}
	if res, body := e.do(c, "GET", "/admin/projects", nil, nil); res.StatusCode != 200 || !strings.Contains(body, pr.Title) {
		t.Error("admin list should still show the hidden project")
	}
	if _, body := e.do(c, "GET", "/admin/projects/"+strconv.FormatInt(pr.ID, 10), nil, nil); !strings.Contains(body, `name="hidden"`) {
		t.Error("project edit page has no Hidden checkbox")
	}
}

func TestLangDisabled(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	if res, _ := e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil); res.Header.Get("Location") != "/admin" {
		t.Fatal("login failed")
	}

	// Post the settings form as-is, turning the given languages off.
	setOff := func(langs ...i18n.Lang) {
		t.Helper()
		form := url.Values{}
		rows, err := e.db.RQ.ListSettings(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		for _, kv := range rows {
			form.Set(kv.Key, kv.Value)
		}
		for _, l := range i18n.Translated {
			form.Del(content.LangDisabledKey(l))
		}
		for _, l := range langs {
			form.Set(content.LangDisabledKey(l), "1")
		}
		res, _ := e.do(c, "POST", "/admin/settings", form, nil)
		if loc := res.Header.Get("Location"); !strings.Contains(loc, "ok=") {
			t.Fatalf("save settings: %d %s", res.StatusCode, loc)
		}
	}

	setOff(i18n.ES)
	for path, want := range map[string]string{
		"/es":                 "/",
		"/es/":                "/",
		"/es/guestbook":       "/guestbook",
		"/es/guestbook?err=x": "/guestbook?err=x",
		"/es/nope":            "/nope",
	} {
		res, _ := e.do(c, "GET", path, nil, nil)
		if res.StatusCode != http.StatusFound || res.Header.Get("Location") != want {
			t.Errorf("%s: want 302 → %s, got %d → %s", path, want, res.StatusCode, res.Header.Get("Location"))
		}
	}
	_, home := e.do(c, "GET", "/", nil, nil)
	if strings.Contains(home, `href="/es`) || strings.Contains(home, `hreflang="es"`) || strings.Contains(home, "es_ES") {
		t.Error("home still points at Spanish")
	}
	if !strings.Contains(home, `href="/ar"`) {
		t.Error("home lost the Arabic link")
	}
	if res, _ := e.do(c, "GET", "/ar/guestbook", nil, nil); res.StatusCode != 200 {
		t.Errorf("/ar/guestbook: %d", res.StatusCode)
	}
	if _, sm := e.do(c, "GET", "/sitemap.xml", nil, nil); strings.Contains(sm, "/es") || !strings.Contains(sm, "/ar") {
		t.Error("sitemap languages wrong with Spanish off")
	}

	setOff(i18n.ES, i18n.AR)
	_, home = e.do(c, "GET", "/", nil, nil)
	if strings.Contains(home, "nav__langs") || strings.Contains(home, "hreflang") {
		t.Error("English-only site still renders the switcher or hreflang")
	}
	if res, _ := e.do(c, "GET", "/ar/personal", nil, nil); res.Header.Get("Location") != "/personal" {
		t.Errorf("/ar/personal: want redirect to /personal, got %d", res.StatusCode)
	}

	setOff()
	if res, _ := e.do(c, "GET", "/es", nil, nil); res.StatusCode != 200 {
		t.Errorf("re-enabled /es: %d", res.StatusCode)
	}
	if _, home := e.do(c, "GET", "/", nil, nil); !strings.Contains(home, `hreflang="es"`) {
		t.Error("home lost Spanish after re-enabling")
	}
}

func TestResume(t *testing.T) {
	pdf := "%PDF-1.7 fake resume " + strings.Repeat("x", 2048)
	var served atomic.Value
	served.Store(pdf)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(served.Load().(string)))
	}))
	defer upstream.Close()

	e := newEnv(t, upstream.URL)
	// New() already kicked off a background fetch; wait for it (and the
	// page rebuild it triggers) to land.
	deadline := time.Now().Add(30 * time.Second)
	for !strings.Contains(e.srv.resume.label(e.srv.store.Get(i18n.EN)), "KB") && time.Now().Before(deadline) {
		e.srv.resume.refresh(context.Background())
		time.Sleep(20 * time.Millisecond)
	}
	for time.Now().Before(deadline) {
		if _, home := e.do(e.client(), "GET", "/", nil, nil); strings.Contains(home, "KB") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	for _, p := range []string{"/resume", "/cv", "/resume/", "/cv/"} {
		res, body := e.do(e.client(), "GET", p, nil, nil)
		if res.StatusCode != 200 || body != pdf {
			t.Fatalf("%s: %d", p, res.StatusCode)
		}
		if res.Header.Get("Content-Type") != "application/pdf" || !strings.HasPrefix(res.Header.Get("Content-Disposition"), "attachment") {
			t.Errorf("%s: headers %v", p, res.Header)
		}
	}
	if _, home := e.do(e.client(), "GET", "/", nil, nil); !strings.Contains(home, "Download PDF · 2 KB") {
		t.Error("home should show the resume size")
	}

	// The admin button refetches right away, ignoring the hourly TTL.
	v2 := "%PDF-1.7 edited resume " + strings.Repeat("y", 4096)
	served.Store(v2)
	anon := e.client()
	if res, _ := e.do(anon, "POST", "/admin/settings/resume", url.Values{}, nil); res.Header.Get("Location") != "/admin/login" {
		t.Error("refetch should require login")
	}
	admin := e.client()
	e.do(admin, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)
	if _, page := e.do(admin, "GET", "/admin/settings", nil, nil); !strings.Contains(page, "Refetch resume now") {
		t.Error("settings should show the refetch button")
	}
	res, _ := e.do(admin, "POST", "/admin/settings/resume", url.Values{}, nil)
	if loc := res.Header.Get("Location"); !strings.Contains(loc, "ok=") {
		t.Fatalf("refetch redirect: %q", loc)
	}
	if _, body := e.do(e.client(), "GET", "/resume", nil, nil); body != v2 {
		t.Error("/resume should serve the refetched PDF")
	}
	if _, home := e.do(e.client(), "GET", "/", nil, nil); !strings.Contains(home, "Download PDF · 4 KB") {
		t.Error("home should show the new resume size")
	}
}

// upload posts a multipart form with one file field.
func (e *env) upload(c *http.Client, path string, fields map[string]string, file []byte) *http.Response {
	e.t.Helper()
	var files map[string][][]byte
	if file != nil {
		files = map[string][][]byte{"file": {file}}
	}
	res, _ := e.multipart(c, path, fields, files)
	return res
}

// multipart posts a multipart form with any number of files per field.
func (e *env) multipart(c *http.Client, path string, fields map[string]string, files map[string][][]byte) (*http.Response, string) {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	for k, fs := range files {
		for i, f := range fs {
			fw, _ := mw.CreateFormFile(k, k+"-"+strconv.Itoa(i)+".bin")
			fw.Write(f)
		}
	}
	mw.Close()
	req, _ := http.NewRequest("POST", e.ts.URL+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Origin", e.ts.URL)
	res, err := c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, string(b)
}

// testPNG is a valid PNG, w pixels wide (different widths, different files).
func testPNG(t *testing.T, w int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, 1))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAdminImageUploads(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	project := map[string]string{"pos": "1", "title": "Alsun", "tone": "#e8643c", "images": "/images/projects/alsun/01.webp"}

	if res, _ := e.multipart(c, "/admin/projects/1", project, map[string][][]byte{"upload-images": {testPNG(t, 1)}}); res.Header.Get("Location") != "/admin/login" {
		t.Fatal("unauthenticated upload should redirect to login")
	}
	e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)

	for _, p := range []string{"/admin/projects/1", "/admin/shelf/new", "/admin/settings", "/admin/backup"} {
		_, page := e.do(c, "GET", p, nil, nil)
		if !strings.Contains(page, `class="upload"`) || !strings.Contains(page, "/_assets/admin.") {
			t.Errorf("%s should have the upload control and the admin script", p)
		}
	}
	if _, page := e.do(c, "GET", "/admin/now/1", nil, nil); strings.Contains(page, "multipart/form-data") {
		t.Error("forms without uploads should stay url-encoded")
	}

	images := func() []string {
		var v string
		if err := e.db.R.QueryRow(`SELECT images FROM projects WHERE id = 1`).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return strings.Split(v, "\n")
	}
	countFiles := func() int {
		n := 0
		filepath.WalkDir(e.uploads.Dir, func(_ string, d fs.DirEntry, _ error) error {
			if d != nil && !d.IsDir() {
				n++
			}
			return nil
		})
		return n
	}

	// A non-image is rejected before anything is stored or saved.
	res, body := e.multipart(c, "/admin/projects/1", project, map[string][][]byte{"upload-images": {testPNG(t, 1), []byte("<svg></svg>")}})
	if res.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "Upload rejected") {
		t.Fatalf("bad upload: status %d", res.StatusCode)
	}
	if got := images(); len(got) != 7 {
		t.Errorf("rejected upload must not change images, got %v", got)
	}

	// An invalid form stores no files.
	bad := map[string]string{"pos": "1", "title": "Alsun", "tone": "nope"}
	if res, _ := e.multipart(c, "/admin/projects/1", bad, map[string][][]byte{"upload-images": {testPNG(t, 9)}}); res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("invalid form: status %d", res.StatusCode)
	}

	res, _ = e.multipart(c, "/admin/projects/1", project, map[string][][]byte{"upload-images": {testPNG(t, 2), testPNG(t, 3)}})
	if !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("upload save: %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	got := images()
	if len(got) != 3 || got[0] != "/images/projects/alsun/01.webp" ||
		!strings.HasPrefix(got[1], "/uploads/projects/") || !strings.HasSuffix(got[2], ".png") || got[1] == got[2] {
		t.Fatalf("images after upload = %v", got)
	}
	if n := countFiles(); n != 2 {
		t.Errorf("want 2 stored files (rejected and invalid posts store none), got %d", n)
	}
	res, img := e.do(e.client(), "GET", got[1], nil, nil)
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/png" || !bytes.Equal([]byte(img), testPNG(t, 2)) {
		t.Fatalf("serve upload: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	if _, home := e.do(e.client(), "GET", "/", nil, nil); !strings.Contains(home, got[1]) {
		t.Error("the home page should show the uploaded screenshot")
	}

	// A single-image field takes one upload, replacing what was there.
	shelf := map[string]string{"pos": "1", "kind": "book", "title": "Dune", "cover": "/images/shelf/old.webp"}
	res, _ = e.multipart(c, "/admin/shelf/new", shelf, map[string][][]byte{"upload-cover": {testPNG(t, 4)}})
	if !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("shelf save: %d", res.StatusCode)
	}
	var cover string
	e.db.R.QueryRow(`SELECT cover FROM favorites WHERE title = 'Dune'`).Scan(&cover)
	if !strings.HasPrefix(cover, "/uploads/shelf/") {
		t.Errorf("cover = %q", cover)
	}

	// Settings: tinkering photos.
	settings := map[string]string{
		"now_updated": "2026-12", "city": "Cairo", "country": "Egypt", "time_zone": "Africa/Cairo", "job_title": "Engineer",
	}
	res, _ = e.multipart(c, "/admin/settings", settings, map[string][][]byte{"upload-tinker_images": {testPNG(t, 5)}})
	if !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("settings save: %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	var tinker string
	e.db.R.QueryRow(`SELECT value FROM settings WHERE key = 'tinker_images'`).Scan(&tinker)
	if !strings.HasPrefix(tinker, "/uploads/tinker/") {
		t.Errorf("tinker_images = %q", tinker)
	}
	res, _ = e.multipart(c, "/admin/settings", settings, map[string][][]byte{"upload-tinker_images": {[]byte("nope")}})
	if !strings.Contains(res.Header.Get("Location"), "err=") {
		t.Errorf("bad settings upload should fail, got %q", res.Header.Get("Location"))
	}
}

func TestAdminImageLibrary(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)

	if _, page := e.do(c, "GET", "/admin/projects/1", nil, nil); strings.Contains(page, "data-library") {
		t.Error("no library without uploaded images")
	}
	// Upload two shelf covers to pick from elsewhere.
	shelf := map[string]string{"pos": "1", "kind": "book", "title": "Dune", "cover": ""}
	e.multipart(c, "/admin/shelf/new", shelf, map[string][][]byte{"upload-cover": {testPNG(t, 4)}})
	var a string
	e.db.R.QueryRow(`SELECT cover FROM favorites WHERE title = 'Dune'`).Scan(&a)
	shelf["title"] = "Emma"
	e.multipart(c, "/admin/shelf/new", shelf, map[string][][]byte{"upload-cover": {testPNG(t, 5)}})
	var b string
	e.db.R.QueryRow(`SELECT cover FROM favorites WHERE title = 'Emma'`).Scan(&b)
	if !strings.HasPrefix(a, uploads.Prefix) || !strings.HasPrefix(b, uploads.Prefix) || a == b {
		t.Fatalf("covers = %q, %q", a, b)
	}

	_, page := e.do(c, "GET", "/admin/projects/1", nil, nil)
	if !strings.Contains(page, "data-library") || !strings.Contains(page, `name="pick-images" value="`+a+`"`) {
		t.Fatal("project form should list uploaded images to pick")
	}
	if _, page := e.do(c, "GET", "/admin/settings", nil, nil); !strings.Contains(page, `name="pick-tinker_images"`) {
		t.Error("settings form should have the library too")
	}

	images := func() string {
		var v string
		e.db.R.QueryRow(`SELECT images FROM projects WHERE id = 1`).Scan(&v)
		return v
	}
	// Picks append, skip duplicates and anything that isn't a stored image.
	form := url.Values{
		"pos": {"1"}, "title": {"Alsun"}, "tone": {"#e8643c"},
		"images":      {"/images/projects/alsun/01.webp\n" + a},
		"pick-images": {a, b, b, "/uploads/../secret.png", "/uploads/shelf/missing.png", "/images/me.webp"},
	}
	if res, _ := e.do(c, "POST", "/admin/projects/1", form, nil); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("pick save: %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	if got, want := images(), "/images/projects/alsun/01.webp\n"+a+"\n"+b; got != want {
		t.Errorf("images = %q, want %q", got, want)
	}

	// Single image: a pick replaces it; an upload beats a pick; empty keeps it.
	cover := func() string {
		var v string
		e.db.R.QueryRow(`SELECT cover FROM favorites WHERE title = 'Dune'`).Scan(&v)
		return v
	}
	var id string
	e.db.R.QueryRow(`SELECT id FROM favorites WHERE title = 'Dune'`).Scan(&id)
	dune := url.Values{"pos": {"1"}, "kind": {"book"}, "title": {"Dune"}, "cover": {a}, "pick-cover": {b}}
	e.do(c, "POST", "/admin/shelf/"+id, dune, nil)
	if got := cover(); got != b {
		t.Errorf("picked cover = %q, want %q", got, b)
	}
	dune.Set("pick-cover", "")
	e.do(c, "POST", "/admin/shelf/"+id, dune, nil)
	if got := cover(); got != a {
		t.Errorf("no pick should keep the typed cover, got %q", got)
	}
	fields := map[string]string{"pos": "1", "kind": "book", "title": "Dune", "cover": a, "pick-cover": b}
	e.multipart(c, "/admin/shelf/"+id, fields, map[string][][]byte{"upload-cover": {testPNG(t, 6)}})
	if got := cover(); got == a || got == b || !strings.HasPrefix(got, "/uploads/shelf/") {
		t.Errorf("an upload should beat a pick, got %q", got)
	}
}

func TestAdminBackup(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()

	if res, _ := e.do(c, "GET", "/admin/backup/download", nil, nil); res.Header.Get("Location") != "/admin/login" {
		t.Fatal("unauthenticated download should redirect to login")
	}
	if res := e.upload(c, "/admin/backup/import", map[string]string{"confirm": "yes"}, []byte("x")); res.Header.Get("Location") != "/admin/login" {
		t.Fatal("unauthenticated import should redirect to login")
	}
	e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)

	shelf := map[string]string{"pos": "1", "kind": "book", "title": "Dune", "cover": ""}
	if res, _ := e.multipart(c, "/admin/shelf/new", shelf, map[string][][]byte{"upload-cover": {testPNG(t, 4)}}); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("shelf save: %q", res.Header.Get("Location"))
	}
	var cover string
	e.db.R.QueryRow(`SELECT cover FROM favorites WHERE title = 'Dune'`).Scan(&cover)

	res, archive := e.do(c, "GET", "/admin/backup/download", nil, nil)
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/zip" {
		t.Fatalf("download: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	if !strings.Contains(res.Header.Get("Content-Disposition"), "attachment") {
		t.Error("download should be an attachment")
	}
	zr, err := zip.NewReader(strings.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	var dump, coverData string
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		switch f.Name {
		case "portfolio.db":
			dump = string(b)
		case "uploads/" + strings.TrimPrefix(cover, uploads.Prefix):
			coverData = string(b)
		}
	}
	if !strings.HasPrefix(dump, "SQLite format 3\x00") || coverData == "" {
		t.Fatalf("archive should hold the database and the cover, got %d entries", len(zr.File))
	}

	// Change the content and lose the image, then restore both.
	const marker = "Changed after the backup."
	e.do(c, "POST", "/admin/now/1", url.Values{"pos": {"1"}, "text": {marker}}, nil)
	if _, home := e.do(c, "GET", "/", nil, nil); !strings.Contains(home, marker) {
		t.Fatal("edit should show on the home page")
	}
	removeCover := func() {
		t.Helper()
		if err := os.Remove(filepath.Join(e.uploads.Dir, strings.TrimPrefix(cover, uploads.Prefix))); err != nil {
			t.Fatal(err)
		}
	}
	removeCover()

	for name, tc := range map[string]struct {
		fields map[string]string
		file   []byte
	}{
		"garbage":     {map[string]string{"confirm": "yes"}, []byte("definitely not a backup")},
		"empty zip":   {map[string]string{"confirm": "yes"}, zipOf(t, map[string][]byte{"readme.txt": []byte("hi")})},
		"bad db":      {map[string]string{"confirm": "yes"}, zipOf(t, map[string][]byte{"portfolio.db": []byte("nope")})},
		"unconfirmed": {nil, []byte(archive)},
		"no file":     {map[string]string{"confirm": "yes"}, nil},
	} {
		if res := e.upload(c, "/admin/backup/import", tc.fields, tc.file); !strings.Contains(res.Header.Get("Location"), "err=") {
			t.Errorf("%s import should fail, got %q", name, res.Header.Get("Location"))
		}
	}
	if _, home := e.do(c, "GET", "/", nil, nil); !strings.Contains(home, marker) {
		t.Fatal("rejected imports must not touch the data")
	}

	res = e.upload(c, "/admin/backup/import", map[string]string{"confirm": "yes"}, []byte(archive))
	if loc := res.Header.Get("Location"); !strings.Contains(loc, "ok=") || !strings.Contains(loc, "1+added") {
		t.Fatalf("import should succeed, got %q", loc)
	}
	if _, home := e.do(c, "GET", "/", nil, nil); strings.Contains(home, marker) {
		t.Error("import should restore the backed-up content")
	}
	var text string
	if err := e.db.R.QueryRow("SELECT text FROM now_lines WHERE id = 1").Scan(&text); err != nil || text == marker {
		t.Errorf("reader pool should see restored data, got %q (%v)", text, err)
	}
	if saved, _ := filepath.Glob(e.db.Path + ".pre-import-*.db"); len(saved) != 1 {
		t.Errorf("want one pre-import copy, got %v", saved)
	}
	if res, img := e.do(e.client(), "GET", cover, nil, nil); res.StatusCode != 200 || img != coverData {
		t.Fatalf("restored upload: %d", res.StatusCode)
	}

	// The app keeps writing to the restored database.
	if res, _ := e.do(c, "POST", "/admin/now/1", url.Values{"pos": {"1"}, "text": {"After import."}}, nil); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Errorf("write after import failed: %q", res.Header.Get("Location"))
	}

	// Older backups: a bare database, and an images-only zip.
	if res := e.upload(c, "/admin/backup/import", map[string]string{"confirm": "yes"}, []byte(dump)); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Errorf("bare .db import should succeed, got %q", res.Header.Get("Location"))
	}
	removeCover()
	legacy := zipOf(t, map[string][]byte{strings.TrimPrefix(cover, uploads.Prefix): []byte(coverData)})
	if loc := e.upload(c, "/admin/backup/import", map[string]string{"confirm": "yes"}, legacy).Header.Get("Location"); !strings.Contains(loc, "1+added") {
		t.Errorf("images-only import should succeed, got %q", loc)
	}
	if res, _ := e.do(e.client(), "GET", cover, nil, nil); res.StatusCode != 200 {
		t.Errorf("legacy restored upload: %d", res.StatusCode)
	}
}

func TestAdminSavedCopies(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	if res, _ := e.do(c, "POST", "/admin/backup/saved", nil, nil); res.Header.Get("Location") != "/admin/login" {
		t.Fatal("unauthenticated snapshot should redirect to login")
	}
	e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)

	if res, _ := e.do(c, "POST", "/admin/backup/saved", nil, nil); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("snapshot: %q", res.Header.Get("Location"))
	}
	saved, err := e.db.ListSaved()
	if err != nil || len(saved) != 1 || saved[0].Label != "manual" || saved[0].Size == 0 {
		t.Fatalf("want one manual copy, got %+v (%v)", saved, err)
	}
	name := saved[0].Name
	if _, page := e.do(c, "GET", "/admin/backup", nil, nil); !strings.Contains(page, name) {
		t.Error("backup page should list the copy")
	}

	// A typed label becomes part of the name.
	if res, _ := e.do(c, "POST", "/admin/backup/saved", url.Values{"label": {"  Before ReDesign!! ../x "}}, nil); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("labelled snapshot: %q", res.Header.Get("Location"))
	}
	saved, _ = e.db.ListSaved()
	if len(saved) != 2 || saved[0].Label != "manual-before-redesign-x" {
		t.Fatalf("want a labelled copy first, got %+v", saved)
	}
	if _, page := e.do(c, "GET", "/admin/backup", nil, nil); !strings.Contains(page, "Saved by hand: before redesign x") {
		t.Error("backup page should show the label")
	}
	labelled := saved[0].Name
	if res, _ := e.do(c, "POST", "/admin/backup/saved/"+labelled+"/delete", url.Values{"confirm": {"yes"}}, nil); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("delete labelled: %q", res.Header.Get("Location"))
	}
	res, body := e.do(c, "GET", "/admin/backup/saved/"+name, nil, nil)
	if res.StatusCode != 200 || !strings.HasPrefix(body, "SQLite format 3\x00") {
		t.Fatalf("download copy: %d", res.StatusCode)
	}
	for _, bad := range []string{"..%2Fportfolio.db", "portfolio.db", "nope.db", e.db.Path[len(filepath.Dir(e.db.Path))+1:] + "-wal"} {
		if res, _ := e.do(c, "GET", "/admin/backup/saved/"+bad, nil, nil); res.StatusCode != 404 {
			t.Errorf("%s: want 404, got %d", bad, res.StatusCode)
		}
	}

	const marker = "Changed after the copy."
	e.do(c, "POST", "/admin/now/1", url.Values{"pos": {"1"}, "text": {marker}}, nil)

	if res, _ := e.do(c, "POST", "/admin/backup/saved/"+name+"/restore", nil, nil); !strings.Contains(res.Header.Get("Location"), "err=") {
		t.Error("unconfirmed switch should fail")
	}
	if _, home := e.do(c, "GET", "/", nil, nil); !strings.Contains(home, marker) {
		t.Fatal("unconfirmed switch must not touch the data")
	}
	if res, _ := e.do(c, "POST", "/admin/backup/saved/"+name+"/restore", url.Values{"confirm": {"yes"}}, nil); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("switch: %q", res.Header.Get("Location"))
	}
	if _, home := e.do(c, "GET", "/", nil, nil); strings.Contains(home, marker) {
		t.Error("switch should restore the copy's content")
	}
	saved, _ = e.db.ListSaved()
	var before string
	for _, s := range saved {
		if s.Label == "pre-switch" {
			before = s.Name
		}
	}
	if len(saved) != 2 || before == "" {
		t.Fatalf("switch should keep the previous database, got %+v", saved)
	}

	// Switch back.
	if res, _ := e.do(c, "POST", "/admin/backup/saved/"+before+"/restore", url.Values{"confirm": {"yes"}}, nil); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("switch back: %q", res.Header.Get("Location"))
	}
	if _, home := e.do(c, "GET", "/", nil, nil); !strings.Contains(home, marker) {
		t.Error("switching back should bring the edit back")
	}

	if res, _ := e.do(c, "POST", "/admin/backup/saved/"+name+"/delete", url.Values{"confirm": {"yes"}}, nil); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Fatalf("delete: %q", res.Header.Get("Location"))
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(e.db.Path), name)); !os.IsNotExist(err) {
		t.Error("delete should remove the copy")
	}
	if _, err := os.Stat(e.db.Path); err != nil {
		t.Errorf("live database must survive: %v", err)
	}
}

// zipOf builds a zip archive from name → content.
func zipOf(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAdminReorderAndToggle(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	ctx := context.Background()
	jsonHdr := map[string]string{"Accept": "application/json"}

	// Logged out, both bounce to the login page.
	if res, _ := e.do(c, "POST", "/admin/routine/order", url.Values{"id": {"2", "1"}}, nil); res.Header.Get("Location") != "/admin/login" {
		t.Fatal("unauthenticated reorder should redirect to login")
	}
	if res, _ := e.do(c, "POST", "/admin/projects/1/toggle", nil, nil); res.Header.Get("Location") != "/admin/login" {
		t.Fatal("unauthenticated toggle should redirect to login")
	}
	e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)

	pos := func(table string) map[int64]int64 {
		t.Helper()
		rows, err := e.db.R.QueryContext(ctx, "SELECT id, pos FROM "+table)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		m := map[int64]int64{}
		for rows.Next() {
			var id, p int64
			if err := rows.Scan(&id, &p); err != nil {
				t.Fatal(err)
			}
			m[id] = p
		}
		return m
	}

	// Reverse the routine: the JS asks for JSON and gets 204.
	ids := []string{"6", "5", "4", "3", "2", "1"}
	if res, _ := e.do(c, "POST", "/admin/routine/order", url.Values{"id": ids}, jsonHdr); res.StatusCode != http.StatusNoContent {
		t.Fatalf("reorder: %d", res.StatusCode)
	}
	if p := pos("routine"); p[6] != 1 || p[1] != 6 {
		t.Errorf("routine not reversed: %v", p)
	}
	if _, page := e.do(c, "GET", "/personal", nil, nil); strings.Index(page, "Sleep (aspirationally)") > strings.Index(page, "Coffee, no screens") {
		t.Error("public page should follow the new order")
	}

	// An unknown id rolls the whole thing back.
	before := pos("routine")
	if res, _ := e.do(c, "POST", "/admin/routine/order", url.Values{"id": {"1", "2", "999"}}, jsonHdr); res.StatusCode != http.StatusNotFound {
		t.Errorf("unknown id: %d", res.StatusCode)
	}
	if after := pos("routine"); after[1] != before[1] || after[2] != before[2] {
		t.Errorf("failed reorder changed positions: %v -> %v", before, after)
	}
	if res, _ := e.do(c, "POST", "/admin/routine/order", url.Values{"id": {"1", "1"}}, jsonHdr); res.StatusCode != http.StatusBadRequest {
		t.Errorf("duplicate id: %d", res.StatusCode)
	}
	// Without JS it's a redirect with a flash.
	if res, _ := e.do(c, "POST", "/admin/routine/order", url.Values{"id": ids}, nil); !strings.Contains(res.Header.Get("Location"), "ok=") {
		t.Errorf("form reorder: %s", res.Header.Get("Location"))
	}
	// Site text has no order.
	if res, _ := e.do(c, "POST", "/admin/ui/order", url.Values{"id": {"x"}}, jsonHdr); res.StatusCode != http.StatusNotFound {
		t.Errorf("ui reorder: %d", res.StatusCode)
	}

	// The shelf orders each kind on its own.
	var movie, book int64
	if err := e.db.W.QueryRowContext(ctx, "INSERT INTO favorites (kind, pos, title) VALUES ('movie', 1, 'M') RETURNING id").Scan(&movie); err != nil {
		t.Fatal(err)
	}
	if err := e.db.W.QueryRowContext(ctx, "INSERT INTO favorites (kind, pos, title) VALUES ('book', 1, 'B') RETURNING id").Scan(&book); err != nil {
		t.Fatal(err)
	}
	mixed := url.Values{"id": {strconv.FormatInt(movie, 10), strconv.FormatInt(book, 10)}}
	if res, _ := e.do(c, "POST", "/admin/shelf/order", mixed, jsonHdr); res.StatusCode != http.StatusBadRequest {
		t.Errorf("mixed kinds: %d", res.StatusCode)
	}
	if res, _ := e.do(c, "POST", "/admin/shelf/order", url.Values{"id": {strconv.FormatInt(book, 10)}}, jsonHdr); res.StatusCode != http.StatusNoContent {
		t.Errorf("one kind: %d", res.StatusCode)
	}

	// Toggling flips the flag and says which way it went.
	flag := func(q string) int64 {
		t.Helper()
		var v int64
		if err := e.db.R.QueryRowContext(ctx, q).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	if res, body := e.do(c, "POST", "/admin/projects/1/toggle", nil, jsonHdr); res.StatusCode != 200 || body != `{"shown":false}` {
		t.Errorf("hide project: %d %s", res.StatusCode, body)
	}
	if flag("SELECT hidden FROM projects WHERE id = 1") != 1 {
		t.Error("project not hidden")
	}
	if res, _ := e.do(c, "POST", "/admin/projects/1/toggle", nil, nil); res.Header.Get("Location") != "/admin/projects?ok=Shown.#row-1" {
		t.Errorf("form toggle: %s", res.Header.Get("Location"))
	}
	if flag("SELECT hidden FROM projects WHERE id = 1") != 0 {
		t.Error("project not shown again")
	}
	// Tech groups store the inverse.
	if _, body := e.do(c, "POST", "/admin/tech/1/toggle", nil, jsonHdr); body != `{"shown":false}` || flag("SELECT visible FROM tech_groups WHERE id = 1") != 0 {
		t.Errorf("hide tech group: %s", body)
	}
	if _, body := e.do(c, "POST", "/admin/guestbook/1/toggle", nil, jsonHdr); body != `{"shown":false}` {
		t.Errorf("hide note: %s", body)
	}
	if res, _ := e.do(c, "POST", "/admin/ui/work.heading/toggle", nil, jsonHdr); res.StatusCode != http.StatusNotFound {
		t.Errorf("ui toggle: %d", res.StatusCode)
	}
	if res, _ := e.do(c, "POST", "/admin/projects/999/toggle", nil, jsonHdr); res.StatusCode != http.StatusNotFound {
		t.Errorf("missing row toggle: %d", res.StatusCode)
	}

	// The list renders the handle and the toggle.
	if _, list := e.do(c, "GET", "/admin/projects", nil, nil); !strings.Contains(list, "data-drag-handle") || !strings.Contains(list, `action="/admin/projects/1/toggle"`) {
		t.Error("list missing drag handle or toggle")
	}
}

func TestAdminSocialPreview(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	if res, _ := e.do(c, "GET", "/admin/social", nil, nil); res.Header.Get("Location") != "/admin/login" {
		t.Fatal("social preview should need a login")
	}
	e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)

	_, page := e.do(c, "GET", "/admin/social?page=/guestbook&lang=es", nil, nil)
	for _, want := range []string{`data-og-preview`, `name="guestbook.title_es"`, `name="site.og_image_alt"`, `name="upload-og_image"`, `og:type&#34; content=&#34;website`} {
		if !strings.Contains(page, want) {
			t.Errorf("social page missing %q", want)
		}
	}

	form := map[string]string{
		"site.title": "Omar | Engineer", "site.title_es": "Omar | Ingeniero", "site.title_ar": "",
		"site.description": "Hello there.", "site.description_es": "", "site.description_ar": "",
		"site.og_site_name": "Omar", "site.og_site_name_es": "", "site.og_site_name_ar": "",
		"site.og_image_alt": "My face", "site.og_image_alt_es": "", "site.og_image_alt_ar": "",
		"og_image": "",
	}
	res, _ := e.multipart(c, "/admin/social?page=/", form, map[string][][]byte{"upload-og_image": {testPNG(t, 6)}})
	if loc := res.Header.Get("Location"); !strings.Contains(loc, "ok=") || !strings.Contains(loc, "page=%2F") {
		t.Fatalf("social save: %d %q", res.StatusCode, loc)
	}
	var img string
	e.db.R.QueryRow(`SELECT value FROM settings WHERE key = 'og_image'`).Scan(&img)
	if !strings.HasPrefix(img, "/uploads/og/") {
		t.Fatalf("og_image = %q", img)
	}

	_, home := e.do(e.client(), "GET", "/", nil, nil)
	for _, want := range []string{
		`<meta property="og:title" content="Omar | Engineer">`,
		`<meta property="og:type" content="profile">`,
		`<meta property="og:description" content="Hello there.">`,
		`<meta property="og:site_name" content="Omar">`,
		`<meta property="og:image" content="https://omareloui.com` + img + `">`,
		`<meta property="og:image:alt" content="My face">`,
		`<meta property="og:image:type" content="image/png">`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home missing %s", want)
		}
	}
	if strings.Contains(home, "og:image:width") {
		t.Error("a custom image has no known size")
	}
	// Empty translations fall back to English; filled ones win.
	_, es := e.do(e.client(), "GET", "/es", nil, nil)
	if !strings.Contains(es, `<meta property="og:title" content="Omar | Ingeniero">`) || !strings.Contains(es, `<meta property="og:description" content="Hello there.">`) {
		t.Error("/es should use its own title and fall back to the English description")
	}
	_, gb := e.do(e.client(), "GET", "/guestbook", nil, nil)
	if !strings.Contains(gb, `<meta property="og:type" content="website">`) || strings.Contains(gb, "profile:") {
		t.Error("guestbook should be a website, without profile tags")
	}

	// A missing required English title is refused.
	form["site.title"] = ""
	if res, _ := e.multipart(c, "/admin/social?page=/", form, nil); !strings.Contains(res.Header.Get("Location"), "err=") {
		t.Errorf("empty title should fail, got %q", res.Header.Get("Location"))
	}
}
