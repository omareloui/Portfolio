package view

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/omareloui/portfolio/internal/content"
	"github.com/omareloui/portfolio/internal/i18n"
)

// Page is the per-page chrome data passed to the layout.
type Page struct {
	Lang        i18n.Lang
	Path        string // unprefixed, e.g. "/personal"; Href adds the language
	Title       string
	Description string
	CSS         string // hashed stylesheet URL
	JS          string // hashed script URL
	Year        int
	Gallery     bool
	ScrollTop   bool
	NoIndex     bool
}

const siteURL = "https://omareloui.com"

func (p Page) title(s *content.Snapshot) string {
	if p.Title == "" {
		return s.T("site.title")
	}
	return p.Title
}

func (p Page) description(s *content.Snapshot) string {
	if p.Description == "" {
		return s.T("site.description")
	}
	return p.Description
}

// Deterministic sparkle positions (no layout shift, same on every render).
type sparkle struct {
	style   string
	twinkle bool
}

var sparkles = func() []sparkle {
	out := make([]sparkle, 14)
	for i := range out {
		x := (i*37 + 11) % 100
		y := (i*53 + 7) % 100
		d := 6 + (i*7)%9
		delay := math.Mod(float64(i)*1.3, 9)
		out[i] = sparkle{
			style:   fmt.Sprintf("left:%d%%;top:%d%%;animation-duration:%ds;animation-delay:-%ss", x, y, d, strconv.FormatFloat(delay, 'f', -1, 64)),
			twinkle: i%3 == 0,
		}
	}
	return out
}()

// Slight, deterministic tilt per guestbook note so the wall looks hand-pinned.
func tilt(i int) string {
	return [...]string{"-2", "1.5", "-1", "2", "-1.5", "1"}[i%6]
}

func pad2(n int) string { return fmt.Sprintf("%02d", n) }

// ---- Contour lines -------------------------------------------------------
// Topographic contour lines: nested, wobbly closed loops. Ported 1:1 from the
// old Astro component (mulberry32 PRNG + Catmull-Rom → cubic Bézier) and
// memoized, since the output only depends on (seed, rings).

var contourCache sync.Map // key "seed/rings" → []string

func contourPaths(seed uint32, rings int) []string {
	key := fmt.Sprintf("%d/%d", seed, rings)
	if v, ok := contourCache.Load(key); ok {
		return v.([]string)
	}

	a := seed
	rand := func() float64 {
		a += 0x6d2b79f5
		t := (a ^ a>>15) * (1 | a)
		t = (t + (t^t>>7)*(61|t)) ^ t
		return float64(t^t>>14) / 4294967296
	}

	type harmonic struct{ k, amp, phase float64 }
	hs := make([]harmonic, 4)
	for i := range hs {
		hs[i] = harmonic{k: float64(i + 2), amp: 0.06 + rand()*0.12, phase: rand() * math.Pi * 2}
	}
	dx, dy := (rand()-0.5)*0.9, (rand()-0.5)*0.9

	const size, points = 400.0, 48
	const c = size / 2
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }

	ring := func(r, t float64) string {
		var pts [points][2]float64
		for i := range pts {
			ang := float64(i) / points * math.Pi * 2
			wobble := 0.0
			for _, h := range hs {
				wobble += h.amp * math.Sin(h.k*ang+h.phase+t*0.6)
			}
			rr := r * (1 + wobble*(0.4+t*0.6))
			pts[i] = [2]float64{
				c + dx*r*0.35*(1-t) + math.Cos(ang)*rr,
				c + dy*r*0.35*(1-t) + math.Sin(ang)*rr,
			}
		}
		var b strings.Builder
		b.Grow(points * 40)
		b.WriteString("M" + f(pts[0][0]) + "," + f(pts[0][1]))
		for i := 0; i < points; i++ {
			p0 := pts[(i-1+points)%points]
			p1 := pts[i]
			p2 := pts[(i+1)%points]
			p3 := pts[(i+2)%points]
			c1 := [2]float64{p1[0] + (p2[0]-p0[0])/6, p1[1] + (p2[1]-p0[1])/6}
			c2 := [2]float64{p2[0] - (p3[0]-p1[0])/6, p2[1] - (p3[1]-p1[1])/6}
			b.WriteString("C" + f(c1[0]) + "," + f(c1[1]) + " " + f(c2[0]) + "," + f(c2[1]) + " " + f(p2[0]) + "," + f(p2[1]))
		}
		b.WriteString("Z")
		return b.String()
	}

	paths := make([]string, rings)
	for i := range paths {
		t := float64(i) / float64(rings-1)
		paths[i] = ring(8+t*(c-14), t)
	}
	contourCache.Store(key, paths)
	return paths
}

// ---- Bento card ----------------------------------------------------------

type CardProps struct {
	Span     int // columns of 12 on desktop (default 6)
	SpanMd   int // tablet columns (default 6, or 12 when Span ≥ 9)
	Rows     int
	Href     string
	External bool
	Tone     string // hover spotlight color
	Label    string
	Class    string
	ID       string
	Tag      string // div (default) | section | article
	Reveal   int
	Attrs    map[string]any
}

// guestbookCard widens to fill the row the "off the clock" card leaves
// behind when the personal page is disabled.
func guestbookCard(pg Page, s *content.Snapshot) CardProps {
	p := CardProps{Span: 4, SpanMd: 6, Href: pg.Href("/guestbook"), Tone: "#e85050", Class: "guestbook-link", Label: s.T("label.guestbook")}
	personalDisabled := s.Settings.PersonalDisabled
	if personalDisabled {
		p.Span, p.SpanMd = 9, 12
	}
	return p
}

func (p CardProps) style() string {
	span := p.Span
	if span == 0 {
		span = 6
	}
	md := p.SpanMd
	if md == 0 {
		md = 6
		if span >= 9 {
			md = 12
		}
	}
	rows := p.Rows
	if rows == 0 {
		rows = 1
	}
	tone := p.Tone
	if tone == "" {
		tone = "var(--accent)"
	}
	return fmt.Sprintf("--span:%d;--span-md:%d;--rows:%d;--tone:%s;--reveal-delay:%d", span, md, rows, tone, p.Reveal)
}

func (p CardProps) class() string {
	c := "card"
	if p.Href != "" {
		c += " card--link"
	}
	if p.Class != "" {
		c += " " + p.Class
	}
	return c
}

func (p CardProps) attrs() map[string]any {
	a := map[string]any{
		"class":          p.class(),
		"style":          p.style(),
		"data-spotlight": true,
		"data-reveal":    true,
	}
	if p.ID != "" {
		a["id"] = p.ID
	}
	if p.Href != "" {
		a["href"] = p.Href
		if p.External {
			a["target"] = "_blank"
			a["rel"] = "noopener"
		}
	}
	for k, v := range p.Attrs {
		a[k] = v
	}
	return a
}

func ariaCurrent(path, href string) string {
	if path == href {
		return "page"
	}
	return ""
}

func ariaCurrentLang(cur, l i18n.Lang) string {
	if cur == l {
		return "true"
	}
	return ""
}

func twice(s []string) []string {
	out := make([]string, 0, len(s)*2)
	out = append(out, s...)
	return append(out, s...)
}

// tabIndex keeps only the selected tab in the tab order (roving tabindex).
func tabIndex(selected bool) string {
	if selected {
		return "0"
	}
	return "-1"
}

// initial is the first letter of s, for a cover placeholder.
func initial(s string) string {
	for _, r := range s {
		return strings.ToUpper(string(r))
	}
	return "?"
}

// joinNonEmpty joins the non-empty parts with sep.
func joinNonEmpty(sep string, parts ...string) string {
	out := parts[:0:0]
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}
