package view

import (
	"context"
	"html"
	"io"
	"slices"
	"strings"

	"github.com/a-h/templ"

	"github.com/omareloui/portfolio/internal/i18n"
)

// Href localizes a site path for the page's language.
func (p Page) Href(path string) string { return p.Lang.Href(path) }

// URL is the absolute URL of the page in its language.
func (p Page) URL() string { return siteURL + p.Lang.Href(p.Path) }

type alternate struct {
	HrefLang string
	URL      string
}

// Alternates lists the page in every served language, plus x-default
// (English). A lone language needs no alternates.
func (p Page) Alternates(langs []i18n.Lang) []alternate {
	if len(langs) < 2 {
		return nil
	}
	out := make([]alternate, 0, len(langs)+1)
	for _, l := range langs {
		out = append(out, alternate{l.HTMLLang(), siteURL + l.Href(p.Path)})
	}
	return append(out, alternate{"x-default", siteURL + p.Path})
}

// inlineOpts tunes inline rendering.
type inlineOpts struct {
	// Drop turns links to these paths into plain text (e.g. /personal when
	// the personal page is hidden; see dropHrefs).
	Drop []string
	// Accent is the class for *text* (default "accent").
	Accent string
}

// inline renders site copy written in the tiny syntax documented on
// i18n.Text: [label](href), ~~scribble~~, *accent*, _emphasis_. Everything
// is HTML-escaped; only http(s), mailto and site-absolute hrefs become links.
func inline(l i18n.Lang, s string, o inlineOpts) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		var b strings.Builder
		text := func(t string) { b.WriteString(html.EscapeString(t)) }
		flush := func() error {
			_, err := io.WriteString(w, b.String())
			b.Reset()
			return err
		}
		accent := o.Accent
		if accent == "" {
			accent = "accent"
		}

		for len(s) > 0 {
			i := strings.IndexAny(s, "[~*_")
			if i < 0 {
				text(s)
				break
			}
			text(s[:i])
			s = s[i:]

			switch {
			case s[0] == '[':
				close := strings.Index(s, "](")
				end := -1
				if close > 0 {
					end = strings.IndexByte(s[close:], ')')
				}
				if close <= 0 || end < 0 {
					break
				}
				label, href := s[1:close], strings.TrimSpace(s[close+2:close+end])
				link, external := linkTarget(l, href)
				if link == "" || slices.Contains(o.Drop, href) {
					text(label)
				} else {
					b.WriteString(`<a href="` + html.EscapeString(link) + `"`)
					if external {
						b.WriteString(` target="_blank" rel="noopener"`)
					}
					b.WriteString(">")
					text(label)
					b.WriteString("</a>")
				}
				s = s[close+end+1:]
				continue

			case strings.HasPrefix(s, "~~"):
				end := strings.Index(s[2:], "~~")
				if end < 0 {
					break
				}
				if err := flush(); err != nil {
					return err
				}
				if err := scribble(s[2:2+end]).Render(ctx, w); err != nil {
					return err
				}
				s = s[2+end+2:]
				continue

			case s[0] == '*':
				end := strings.IndexByte(s[1:], '*')
				if end <= 0 {
					break
				}
				b.WriteString(`<span class="` + html.EscapeString(accent) + `">`)
				text(s[1 : 1+end])
				b.WriteString("</span>")
				s = s[1+end+1:]
				continue

			case s[0] == '_':
				// Only at a word start, so snake_case survives.
				prev := b.String()
				atStart := prev == "" || strings.HasSuffix(prev, " ") || strings.HasSuffix(prev, "\n")
				end := strings.IndexByte(s[1:], '_')
				if !atStart || end <= 0 {
					break
				}
				b.WriteString("<em>")
				text(s[1 : 1+end])
				b.WriteString("</em>")
				s = s[1+end+1:]
				continue
			}
			// Not markup: emit the character literally.
			text(s[:1])
			s = s[1:]
		}
		return flush()
	})
}

// linkTarget validates and localizes an inline href.
func linkTarget(l i18n.Lang, href string) (link string, external bool) {
	switch {
	case strings.HasPrefix(href, "/") && !strings.HasPrefix(href, "//"):
		return l.Href(href), false
	case strings.HasPrefix(href, "https://"), strings.HasPrefix(href, "http://"):
		return href, true
	case strings.HasPrefix(href, "mailto:"):
		return href, false
	}
	return "", false
}
