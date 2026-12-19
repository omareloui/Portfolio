package i18n

import "testing"

func TestHrefAndFromPath(t *testing.T) {
	for _, tc := range []struct {
		l          Lang
		path, want string
	}{
		{EN, "/", "/"}, {EN, "/personal", "/personal"},
		{ES, "/", "/es"}, {ES, "/personal", "/es/personal"}, {AR, "/#contact", "/ar#contact"},
		{AR, "https://x.y/z", "https://x.y/z"}, {AR, "//evil.com", "//evil.com"},
	} {
		if got := tc.l.Href(tc.path); got != tc.want {
			t.Errorf("Href(%s, %q) = %q, want %q", tc.l, tc.path, got, tc.want)
		}
	}
	for _, tc := range []struct {
		path string
		l    Lang
		rest string
	}{
		{"/", EN, "/"}, {"/es", ES, "/"}, {"/es/", ES, "/"}, {"/ar/guestbook", AR, "/guestbook"},
		{"/esx", EN, "/esx"}, {"/personal", EN, "/personal"},
	} {
		if l, rest := FromPath(tc.path); l != tc.l || rest != tc.rest {
			t.Errorf("FromPath(%q) = %s %q", tc.path, l, rest)
		}
	}
}

func TestPickAndMonth(t *testing.T) {
	if Pick(ES, "en", "  ", "ar") != "en" || Pick(AR, "en", "es", "ar") != "ar" || Pick(EN, "en", "es", "ar") != "en" {
		t.Error("Pick")
	}
	if FormatMonth(ES, "2026-10") != "oct 2026" || FormatMonth(AR, "2023-03") != "مارس 2023" || FormatMonth(EN, "") != "" {
		t.Error("FormatMonth")
	}
	if FormatMonth(EN, "Oct 2026") != "Oct 2026" {
		t.Error("non-month values pass through")
	}
}

func TestDefaultsComplete(t *testing.T) {
	for k, v := range Defaults {
		if v.EN == "" || v.ES == "" || v.AR == "" {
			t.Errorf("%s: missing a language", k)
		}
	}
}
