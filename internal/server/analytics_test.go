package server

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const browserUA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36"

func (e *env) hit(c *http.Client, body, ua string) *http.Response {
	e.t.Helper()
	req, _ := http.NewRequest("POST", e.ts.URL+"/a/e", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", e.ts.URL)
	req.Header.Set("User-Agent", ua)
	res, err := c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	res.Body.Close()
	return res
}

type hitRow struct {
	Kind, Path, Lang, Target, Referrer, Visitor, Device, Browser, OS string
	New                                                              int
}

func (e *env) hits() []hitRow {
	e.t.Helper()
	if err := e.srv.analytics.Flush(context.Background()); err != nil {
		e.t.Fatal(err)
	}
	rows, err := e.db.R.Query(`SELECT kind, path, lang, target, referrer, visitor, device, browser, os, new FROM hits ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []hitRow
	for rows.Next() {
		var h hitRow
		if err := rows.Scan(&h.Kind, &h.Path, &h.Lang, &h.Target, &h.Referrer, &h.Visitor, &h.Device, &h.Browser, &h.OS, &h.New); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, h)
	}
	return out
}

// consented is a client that accepted the cookie banner.
func (e *env) consented() *http.Client {
	c := e.client()
	u, _ := url.Parse(e.ts.URL)
	c.Jar.SetCookies(u, []*http.Cookie{{Name: "consent", Value: "yes", Path: "/"}})
	return c
}

func TestAnalyticsBeacon(t *testing.T) {
	e := newEnv(t, "")
	c := e.consented()

	if res := e.hit(c, `{"k":"pageview","p":"/es/personal","r":"https://www.google.com/search?q=x"}`, browserUA); res.StatusCode != http.StatusNoContent {
		t.Fatalf("pageview: %d", res.StatusCode)
	}
	// Same browser again: the cookie makes it a returning visitor.
	e.hit(c, `{"k":"pageview","p":"/","r":"`+e.ts.URL+`/guestbook"}`, browserUA)
	e.hit(c, `{"k":"outbound","p":"/","t":"https://github.com/omareloui#readme"}`, browserUA)

	// Rejected or ignored.
	for _, tc := range []struct {
		body, ua string
		status   int
	}{
		{`{"k":"pageview","p":"/"}`, "Googlebot/2.1 (+http://www.google.com/bot.html)", 204}, // bot
		{`{"k":"pageview","p":"/"}`, "", 204},                                                // no UA
		{`{"k":"pageview","p":"/nope"}`, browserUA, 204},                                     // 404 page
		{`{"k":"resume","p":"/"}`, browserUA, 400},                                           // client can't send this kind
		{`{"k":"outbound","p":"/","t":"javascript:alert(1)"}`, browserUA, 400},
		{`{"k":"outbound","p":"/","t":"` + e.ts.URL + `/personal"}`, browserUA, 400}, // not outbound
		{`not json`, browserUA, 400},
	} {
		if res := e.hit(e.client(), tc.body, tc.ua); res.StatusCode != tc.status {
			t.Errorf("%s (%q): got %d, want %d", tc.body, tc.ua, res.StatusCode, tc.status)
		}
	}

	hs := e.hits()
	if len(hs) != 3 {
		t.Fatalf("want 3 hits, got %+v", hs)
	}
	first, second, out := hs[0], hs[1], hs[2]
	if first.Kind != "pageview" || first.Path != "/personal" || first.Lang != "es" || first.Referrer != "google.com" || first.New != 1 {
		t.Errorf("first hit: %+v", first)
	}
	if first.Browser != "Chrome" || first.OS != "Linux" || first.Device != "Desktop" {
		t.Errorf("agent: %+v", first)
	}
	if second.Visitor != first.Visitor || second.New != 0 || second.Referrer != "" {
		t.Errorf("second hit should be the same returning visitor with an internal referrer: %+v", second)
	}
	if out.Kind != "outbound" || out.Target != "https://github.com/omareloui" {
		t.Errorf("outbound hit: %+v", out)
	}
}

func TestAnalyticsServerSideHits(t *testing.T) {
	e := newEnv(t, "")
	c := e.consented()
	ua := map[string]string{"User-Agent": browserUA}

	e.do(c, "GET", "/resume", nil, ua)
	e.do(c, "POST", "/guestbook", url.Values{"name": {"Ann"}, "message": {"hi"}, "lang": {"en"}, "t": {e.signToken()}}, ua)
	e.do(c, "POST", "/guestbook/1/heart", url.Values{}, ua) // heart
	e.do(c, "POST", "/guestbook/1/heart", url.Values{}, ua) // un-heart: not counted

	var kinds []string
	for _, h := range e.hits() {
		kinds = append(kinds, h.Kind)
	}
	if got := strings.Join(kinds, ","); got != "resume,sign,heart" {
		t.Fatalf("kinds: %s", got)
	}
}

func TestAnalyticsSkipsAdmin(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil)
	e.hit(c, `{"k":"pageview","p":"/"}`, browserUA)
	if hs := e.hits(); len(hs) != 0 {
		t.Fatalf("admin visit counted: %+v", hs)
	}

	for _, p := range []string{"/admin", "/admin/analytics", "/admin/analytics?range=7d", "/admin/analytics?range=12m", "/admin/analytics?range=all"} {
		if res, body := e.do(c, "GET", p, nil, nil); res.StatusCode != 200 {
			t.Fatalf("%s: %d %s", p, res.StatusCode, body)
		}
	}
}

func TestAnalyticsOptOut(t *testing.T) {
	e := newEnv(t, "")
	for _, hdr := range []string{"Sec-GPC", "DNT"} {
		req, _ := http.NewRequest("POST", e.ts.URL+"/a/e", strings.NewReader(`{"k":"pageview","p":"/"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", browserUA)
		req.Header.Set(hdr, "1")
		res, err := e.client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusNoContent || len(res.Cookies()) != 0 {
			t.Errorf("%s: status %d, cookies %v", hdr, res.StatusCode, res.Cookies())
		}
	}
	if hs := e.hits(); len(hs) != 0 {
		t.Fatalf("opted-out visits recorded: %+v", hs)
	}
}

func TestAnalyticsConsent(t *testing.T) {
	e := newEnv(t, "")
	u, _ := url.Parse(e.ts.URL)
	vid := func(c *http.Client) string {
		for _, ck := range c.Jar.Cookies(u) {
			if ck.Name == "vid" {
				return ck.Value
			}
		}
		return ""
	}

	// Undecided: counted, but anonymously and without a cookie.
	undecided := e.client()
	e.hit(undecided, `{"k":"pageview","p":"/"}`, browserUA)
	if vid(undecided) != "" {
		t.Fatal("visitor cookie set before consent")
	}

	// Accepted: identified.
	c := e.consented()
	e.hit(c, `{"k":"pageview","p":"/"}`, browserUA)
	id := vid(c)
	if id == "" {
		t.Fatal("no visitor cookie after consent")
	}

	// Changed their mind: nothing recorded and the cookie is cleared.
	c.Jar.SetCookies(u, []*http.Cookie{{Name: "consent", Value: "no", Path: "/"}})
	e.hit(c, `{"k":"pageview","p":"/"}`, browserUA)
	if vid(c) != "" {
		t.Fatal("visitor cookie kept after declining")
	}

	// The banner's "Decline" also clears it directly.
	c2 := e.consented()
	e.hit(c2, `{"k":"pageview","p":"/"}`, browserUA)
	if res, _ := e.do(c2, "POST", "/a/forget", nil, nil); res.StatusCode != http.StatusNoContent || vid(c2) != "" {
		t.Fatalf("forget: %d, vid %q", res.StatusCode, vid(c2))
	}

	hs := e.hits()[:2]
	if len(hs) != 2 || hs[0].Visitor != "" || hs[0].New != 0 || hs[1].Visitor != id || hs[1].New != 1 {
		t.Fatalf("hits: %+v", hs)
	}
}

func TestPrivacyPage(t *testing.T) {
	e := newEnv(t, "")
	c := e.client()
	for _, p := range []string{"/privacy", "/es/privacy", "/ar/privacy"} {
		res, body := e.do(c, "GET", p, nil, nil)
		if res.StatusCode != 200 || !strings.Contains(body, "db-ip.com") {
			t.Errorf("%s: %d", p, res.StatusCode)
		}
	}
	if _, body := e.do(c, "GET", "/", nil, nil); !strings.Contains(body, `href="/privacy"`) {
		t.Error("footer doesn't link to /privacy")
	}
	if _, body := e.do(c, "GET", "/sitemap.xml", nil, nil); !strings.Contains(body, "/es/privacy") {
		t.Error("sitemap misses /privacy")
	}
	if _, body := e.do(c, "GET", "/es/privacy", nil, nil); !strings.Contains(body, "data-consent-open") || !strings.Contains(body, `data-consent hidden`) {
		t.Error("privacy page misses the banner or its reopen button")
	}
	// The beacon accepts it as a known page.
	e.hit(c, `{"k":"pageview","p":"/es/privacy"}`, browserUA)
	if hs := e.hits(); len(hs) != 1 || hs[0].Path != "/privacy" || hs[0].Lang != "es" {
		t.Fatalf("hits: %+v", hs)
	}
}
