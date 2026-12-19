package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	h, err := HashPassword("correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$") {
		t.Fatalf("unexpected format %q", h)
	}
	if !CheckPassword(h, "correct-horse-battery") {
		t.Error("right password rejected")
	}
	if CheckPassword(h, "correct-horse-batterY") || CheckPassword("garbage", "x") {
		t.Error("wrong password accepted")
	}
}

func TestSessions(t *testing.T) {
	s := NewSessions([]byte("0123456789abcdef0123456789abcdef"), true)
	rec := httptest.NewRecorder()
	s.Login(rec)
	cookie := rec.Result().Cookies()[0]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Errorf("cookie flags: %+v", cookie)
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(cookie)
	if !s.IsAdmin(req) {
		t.Fatal("valid session rejected")
	}

	other := NewSessions([]byte("ffffffffffffffffffffffffffffffff"), true)
	if other.IsAdmin(req) {
		t.Error("session signed with another key accepted")
	}

	exp, sig, _ := strings.Cut(cookie.Value, ".")
	for _, v := range []string{exp + "0." + sig, "1." + s.sign("1"), "", "nodot"} {
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(&http.Cookie{Name: CookieName, Value: v})
		if s.IsAdmin(r) {
			t.Errorf("tampered/expired session %q accepted", v)
		}
	}
}
