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

func TestLayout(t *testing.T) {
	seen := map[string]string{}
	for _, p := range Layout {
		for _, s := range p.Sections {
			where := p.Name + " / " + s.Name
			for _, k := range s.Keys {
				if _, ok := Defaults[k]; !ok {
					t.Errorf("%s: %q is not in Defaults", where, k)
				}
				if prev, dup := seen[k]; dup {
					t.Errorf("%q is in both %s and %s", k, prev, where)
				}
				seen[k] = where
			}
		}
	}
	for k := range Defaults {
		if _, ok := seen[k]; !ok {
			t.Errorf("%q has no page/section in Layout", k)
		}
	}
}
