// Package i18n defines the site's languages and the helpers shared by the
// content loader, the views, the server and the admin.
//
// English is the base language: it lives in the plain DB columns and is the
// fallback for every missing translation. Other languages live in sibling
// columns named <col>_<lang> (e.g. title_es, title_ar).
package i18n

import (
	"strconv"
	"strings"
)

type Lang string

const (
	EN Lang = "en"
	ES Lang = "es"
	AR Lang = "ar"
)

// All lists every language, English first.
var All = []Lang{EN, ES, AR}

// Translated lists the non-base languages (the ones with suffixed columns).
var Translated = []Lang{ES, AR}

// Parse returns the language for a code, falling back to English.
func Parse(code string) Lang {
	for _, l := range All {
		if string(l) == code {
			return l
		}
	}
	return EN
}

// Suffix is the DB column suffix: "" for English, "_es", "_ar".
func (l Lang) Suffix() string {
	if l == EN {
		return ""
	}
	return "_" + string(l)
}

// Col returns the column holding col in this language.
func (l Lang) Col(col string) string { return col + l.Suffix() }

// Prefix is the URL prefix: "" for English, "/es", "/ar".
func (l Lang) Prefix() string {
	if l == EN {
		return ""
	}
	return "/" + string(l)
}

// HTMLLang is the value of <html lang> and hreflang.
func (l Lang) HTMLLang() string {
	if l == AR {
		return "ar-EG"
	}
	return string(l)
}

// Locale is the Open Graph locale.
func (l Lang) Locale() string {
	switch l {
	case ES:
		return "es_ES"
	case AR:
		return "ar_EG"
	}
	return "en_US"
}

func (l Lang) Dir() string {
	if l == AR {
		return "rtl"
	}
	return "ltr"
}

func (l Lang) RTL() bool { return l == AR }

// Name is the language's own name, for the switcher.
func (l Lang) Name() string {
	switch l {
	case ES:
		return "Español"
	case AR:
		return "عربي"
	}
	return "English"
}

// Short is the switcher's compact label.
func (l Lang) Short() string {
	if l == AR {
		return "ع"
	}
	return strings.ToUpper(string(l))
}

// Href localizes a site-absolute path: Href(ES, "/personal") = "/es/personal",
// Href(ES, "/") = "/es". Anything not starting with a single "/" is returned
// unchanged.
func (l Lang) Href(path string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || l == EN {
		return path
	}
	if path == "/" {
		return l.Prefix()
	}
	if strings.HasPrefix(path, "/#") || strings.HasPrefix(path, "/?") {
		return l.Prefix() + path[1:]
	}
	return l.Prefix() + path
}

// FromPath splits a request path into its language and the unprefixed path:
// "/es/personal" → (ES, "/personal"), "/ar" → (AR, "/"), "/x" → (EN, "/x").
func FromPath(path string) (Lang, string) {
	for _, l := range Translated {
		p := l.Prefix()
		if path == p || path == p+"/" {
			return l, "/"
		}
		if strings.HasPrefix(path, p+"/") {
			return l, path[len(p):]
		}
	}
	return EN, path
}

// Pick returns the value for l, falling back to English when it's empty.
func Pick(l Lang, en, es, ar string) string {
	var v string
	switch l {
	case ES:
		v = es
	case AR:
		v = ar
	}
	if strings.TrimSpace(v) == "" {
		return en
	}
	return v
}

var months = map[Lang][12]string{
	EN: {"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
	ES: {"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sept", "oct", "nov", "dic"},
	AR: {"يناير", "فبراير", "مارس", "أبريل", "مايو", "يونيو", "يوليو", "أغسطس", "سبتمبر", "أكتوبر", "نوفمبر", "ديسمبر"},
}

// ParseMonth parses "YYYY-MM".
func ParseMonth(v string) (year, month int, ok bool) {
	if len(v) != 7 || v[4] != '-' {
		return 0, 0, false
	}
	y, err1 := strconv.Atoi(v[:4])
	m, err2 := strconv.Atoi(v[5:])
	if err1 != nil || err2 != nil || m < 1 || m > 12 {
		return 0, 0, false
	}
	return y, m, true
}

// FormatMonth renders "2026-10" as "Oct 2026" / "oct 2026" / "أكتوبر 2026".
// Values that aren't "YYYY-MM" are returned as-is.
func FormatMonth(l Lang, v string) string {
	y, m, ok := ParseMonth(v)
	if !ok {
		return v
	}
	names, ok := months[l]
	if !ok {
		names = months[EN]
	}
	return names[m-1] + " " + strconv.Itoa(y)
}

// Format replaces {name} placeholders: Format("{n} left", "n", "3").
func Format(s string, kv ...string) string {
	if len(kv) == 0 || !strings.Contains(s, "{") {
		return s
	}
	pairs := make([]string, 0, len(kv))
	for i := 0; i+1 < len(kv); i += 2 {
		pairs = append(pairs, "{"+kv[i]+"}", kv[i+1])
	}
	return strings.NewReplacer(pairs...).Replace(s)
}
