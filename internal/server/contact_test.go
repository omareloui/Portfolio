package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/omareloui/portfolio/internal/mail"
)

// fakeMail records messages instead of sending them.
type fakeMail struct {
	mu   sync.Mutex
	msgs []mail.Msg
	err  error
}

func (f *fakeMail) Send(_ context.Context, m mail.Msg) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.msgs = append(f.msgs, m)
	return nil
}

func (f *fakeMail) all() []mail.Msg {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]mail.Msg(nil), f.msgs...)
}

// wait polls until n messages arrived (alerts are sent in the background).
func (f *fakeMail) wait(t *testing.T, n int) []mail.Msg {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if m := f.all(); len(m) >= n {
			return m
		}
		time.Sleep(10 * time.Millisecond)
	}
	m := f.all()
	t.Fatalf("got %d mails, want %d: %+v", len(m), n, m)
	return nil
}

func adminLogin(t *testing.T, e *env, c *http.Client) {
	t.Helper()
	if res, _ := e.do(c, "POST", "/admin/login", url.Values{"password": {testPassword}}, nil); res.Header.Get("Location") != "/admin" {
		t.Fatalf("login failed: %v", res.Header.Get("Location"))
	}
}

func newMailEnv(t *testing.T) (*env, *fakeMail) {
	fm := &fakeMail{}
	return newEnvWith(t, "", func(c *Config) { c.Mail = fm }), fm
}

func TestContactForm(t *testing.T) {
	e, fm := newMailEnv(t)
	c := e.client()

	send := func(v url.Values) string {
		t.Helper()
		res, _ := e.do(c, "POST", "/contact", v, nil)
		if res.StatusCode != http.StatusSeeOther {
			t.Fatalf("contact: status %d", res.StatusCode)
		}
		return res.Header.Get("Location")
	}
	form := func(name, email, msg string) url.Values {
		return url.Values{"name": {name}, "email": {email}, "message": {msg}, "lang": {"en"}, "t": {e.signToken()}}
	}

	if _, page := e.do(c, "GET", "/", nil, nil); !strings.Contains(page, `action="/contact"`) {
		t.Fatal("home page has no contact form")
	}

	if loc := send(form("Ada", "ada@example.com", "Hi Omar")); loc != "/?contact=sent#contact" {
		t.Fatalf("valid message redirected to %q", loc)
	}
	got := fm.all()
	if len(got) != 1 {
		t.Fatalf("want 1 mail, got %d", len(got))
	}
	if m := got[0]; m.To != "contact@omareloui.com" || m.ReplyTo != "ada@example.com" || !strings.Contains(m.Subject, "Ada") || !strings.Contains(m.Text, "Hi Omar") {
		t.Fatalf("bad mail: %+v", m)
	}

	hp := form("Bot", "bot@example.com", "spam")
	hp.Set("website", "http://spam")
	if loc := send(hp); !strings.Contains(loc, "contact=sent") {
		t.Error("honeypot should look like success")
	}
	for name, v := range map[string]url.Values{
		"missing email": form("Ada", "", "hi"),
		"bad email":     form("Ada", "not an email", "hi"),
		"named email":   form("Ada", "Ada <ada@example.com>", "hi"),
		"too long":      form("Ada", "ada@example.com", strings.Repeat("a", 4001)),
		"links":         form("Ada", "ada@example.com", "http://a http://b http://c http://d"),
	} {
		if loc := send(v); !strings.Contains(loc, "contact_error=") {
			t.Errorf("%s accepted: %q", name, loc)
		}
	}
	if n := len(fm.all()); n != 1 {
		t.Fatalf("rejected messages were sent: %d mails", n)
	}

	// 1 sent from this IP; 2 more allowed, then blocked.
	send(form("Ada", "ada@example.com", "two"))
	send(form("Ada", "ada@example.com", "three"))
	if loc := send(form("Ada", "ada@example.com", "four")); !strings.Contains(loc, "contact_error=") {
		t.Error("rate limit not enforced")
	}

	// Spanish form comes back to the Spanish page.
	e2, fm2 := newMailEnv(t)
	fm2.err = errors.New("ses down")
	res, _ := e2.do(e2.client(), "POST", "/contact", url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "message": {"hola"}, "lang": {"es"}, "t": {e2.signToken()}}, nil)
	if loc := res.Header.Get("Location"); !strings.HasPrefix(loc, "/es?contact_error=") {
		t.Errorf("send failure redirected to %q", loc)
	}
}

func TestContactFormToken(t *testing.T) {
	e, fm := newMailEnv(t)
	c := e.client()
	post := func(tok string) string {
		res, _ := e.do(c, "POST", "/contact", url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "message": {"hi"}, "t": {tok}}, nil)
		return res.Header.Get("Location")
	}

	if _, page := e.do(c, "GET", "/", nil, nil); !strings.Contains(page, "data-contact-token") {
		t.Fatal("contact form has no token field")
	}
	res, body := e.do(c, "GET", "/contact/token", nil, nil)
	var st struct{ T string }
	if err := json.Unmarshal([]byte(body), &st); err != nil || st.T == "" {
		t.Fatalf("no token: %s", body)
	}
	if cc := res.Header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("token Cache-Control = %q", cc)
	}

	// Sent right away: looks sent, but nothing goes out.
	if loc := post(st.T); loc != "/?contact=sent#contact" {
		t.Errorf("instant send: %q", loc)
	}
	for _, tok := range []string{"", "123.abc", e.srv.signToken(time.Now().Add(-48 * time.Hour))} {
		if loc := post(tok); !strings.Contains(loc, "contact_error=") {
			t.Errorf("token %q accepted: %q", tok, loc)
		}
	}
	if n := len(fm.all()); n != 0 {
		t.Fatalf("dropped messages were sent: %d mails", n)
	}
	// None of those used up the hourly allowance.
	for range contactsPerHour {
		if loc := post(e.signToken()); loc != "/?contact=sent#contact" {
			t.Errorf("valid token rejected: %q", loc)
		}
	}
	if n := len(fm.all()); n != contactsPerHour {
		t.Errorf("want %d mails, got %d", contactsPerHour, n)
	}
}

func TestRateKey(t *testing.T) {
	for in, want := range map[string]string{
		"203.0.113.7":          "203.0.113.7",
		"::ffff:203.0.113.7":   "203.0.113.7",
		"2001:db8:1:2:aaaa::1": "2001:db8:1:2::/64",
		"2001:db8:1:2:bbbb::9": "2001:db8:1:2::/64",
		"not-an-ip":            "not-an-ip",
	} {
		if got := rateKey(in); got != want {
			t.Errorf("rateKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestContactFormWithoutMail(t *testing.T) {
	e := newEnv(t, "")
	res, _ := e.do(e.client(), "POST", "/contact", url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "message": {"hi"}, "t": {e.signToken()}}, nil)
	if loc := res.Header.Get("Location"); !strings.Contains(loc, "contact_error=") {
		t.Errorf("no mailer should report an error, got %q", loc)
	}
}

func TestContactFormHidden(t *testing.T) {
	e, _ := newMailEnv(t)
	c := e.client()
	adminLogin(t, e, c)
	setVisibility(t, e, c, "hide_contact_form")
	if _, page := e.do(c, "GET", "/", nil, nil); strings.Contains(page, `action="/contact"`) {
		t.Error("hidden contact form still rendered")
	}
	c2 := e.client()
	if res, _ := e.do(c2, "POST", "/contact", url.Values{"name": {"Ada"}}, nil); res.StatusCode != http.StatusNotFound {
		t.Errorf("hidden contact form: status %d", res.StatusCode)
	}
	if res, _ := e.do(c2, "GET", "/contact/token", nil, nil); res.StatusCode != http.StatusNotFound {
		t.Errorf("hidden contact form token: status %d", res.StatusCode)
	}
}

func TestGuestbookAlert(t *testing.T) {
	e, fm := newMailEnv(t)
	c := e.client()
	e.do(c, "POST", "/guestbook", url.Values{"name": {"Ada"}, "message": {"Lovely site"}, "t": {e.signToken()}}, nil)
	m := fm.wait(t, 1)[0]
	if !strings.Contains(m.Subject, "Ada") || !strings.Contains(m.Text, "Lovely site") || !strings.Contains(m.Text, "#note-") {
		t.Fatalf("bad alert: %+v", m)
	}

	// Turned off from the settings: no alert.
	if _, err := e.db.W.Exec(`UPDATE settings SET value = '0' WHERE key = 'notify_guestbook'`); err != nil {
		t.Fatal(err)
	}
	if err := e.srv.store.Reload(t.Context()); err != nil {
		t.Fatal(err)
	}
	e.do(e.client(), "POST", "/guestbook", url.Values{"name": {"Bob"}, "message": {"Hi"}, "t": {e.signToken()}}, nil)
	time.Sleep(100 * time.Millisecond)
	if n := len(fm.all()); n != 1 {
		t.Errorf("alert sent while off: %d mails", n)
	}
}

func TestAdminAlerts(t *testing.T) {
	e, fm := newMailEnv(t)

	adminLogin(t, e, e.client())
	if m := fm.wait(t, 1)[0]; !strings.Contains(m.Subject, "new login") {
		t.Fatalf("want a login alert, got %+v", m)
	}

	// Five wrong passwords are allowed; the sixth locks out and alerts once.
	c := e.client()
	for range 8 {
		e.do(c, "POST", "/admin/login", url.Values{"password": {"wrong"}}, nil)
	}
	if m := fm.wait(t, 2)[1]; !strings.Contains(m.Subject, "locked out") {
		t.Fatalf("want a lockout alert, got %+v", m)
	}
	time.Sleep(100 * time.Millisecond)
	if n := len(fm.all()); n != 2 {
		t.Errorf("want 2 alerts, got %d", n)
	}
}
