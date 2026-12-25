package admin

import (
	"slices"
	"strings"

	"github.com/omareloui/portfolio/internal/content"
	"github.com/omareloui/portfolio/internal/i18n"
)

// Field kinds understood by the generic form.
const (
	Text     = "text"
	Textarea = "textarea"
	Lines    = "lines" // one item per line
	Int      = "int"
	Bool     = "bool"
	Select   = "select"
	Color    = "color"
	URL      = "url"
	DateTime = "datetime" // RFC3339 or YYYY-MM-DD, stored as UTC "2006-01-02T15:04:05Z"
	Month    = "month"    // YYYY-MM, shown per language on the site
	Images   = "images"   // image paths, one per line; files can be uploaded
	Image    = "image"    // one image path; a file can be uploaded
)

type Field struct {
	Col     string // column name (trusted: never comes from the request)
	Label   string
	Kind    string
	Options []string
	Hint    string
	Opt     bool // may be empty
	// I18n fields also have <col>_es and <col>_ar columns. Only English is
	// required; empty translations fall back to it on the site.
	I18n bool
	// Upload is the sub-directory files uploaded to an Images / Image field
	// are stored in (trusted: never comes from the request).
	Upload string
	// Group is the fieldset a setting is shown in (settings only).
	Group string
}

// uploadName is the form name of the file input for an Images / Image field.
func (f Field) uploadName() string { return "upload-" + f.Col }

// pickName is the form name of the images picked from the library for an
// Images / Image field.
func (f Field) pickName() string { return "pick-" + f.Col }

// cols is the field's columns: just Col, or Col plus one per translation.
func (f Field) cols() []string {
	if !f.I18n {
		return []string{f.Col}
	}
	out := []string{f.Col}
	for _, l := range i18n.Translated {
		out = append(out, l.Col(f.Col))
	}
	return out
}

type Resource struct {
	Slug    string
	Title   string
	Page    string // public page it belongs to, for the admin menu (see Pages)
	Table   string
	PK      string // primary key column (default "id", an integer)
	Fields  []Field
	List    []string // columns shown in the list view
	Ordered bool     // has a `pos` column
	// SortScope is the column rows are ordered within (e.g. shelf orders
	// each kind on its own); "" orders the whole table as one list.
	SortScope string
	NoCreate  bool
	NoDelete  bool
	OrderBy   string
	// Describe returns extra help for a row's edit page (optional).
	Describe func(id string) string
	// Group splits the list view into pages and sections (optional).
	Group func(rows []Row) []RowPage
	// Anchor is the list-view element id holding a row, to return to after
	// editing it (optional).
	Anchor func(id string) string
	// Note is a short hint shown under a row's key in a grouped list (optional).
	Note func(id string) string
}

// RowPage and RowSection are a grouped list view; Anchor is the element id
// the table of contents links to.
type RowPage struct {
	Name, Anchor string
	Sections     []RowSection
}

type RowSection struct {
	Name, Anchor string
	Rows         []Row
}

// listURL is the list view, scrolled to the row with this id when known.
func (r *Resource) listURL(id string) string {
	u := "/admin/" + r.Slug
	if r.Anchor != nil && id != "" {
		if a := r.Anchor(id); a != "" {
			u += "#" + a
		}
	}
	return u
}

// linkCol is the list column that links to a row's edit page: the first
// one that names the row rather than ordering it.
func (r *Resource) linkCol() string {
	for _, c := range r.List {
		if c != "pos" && c != "kind" {
			return c
		}
	}
	return r.List[0]
}

func (r *Resource) pk() string {
	if r.PK == "" {
		return "id"
	}
	return r.PK
}

// hasI18n reports whether any field is translatable.
func (r *Resource) hasI18n() bool {
	for _, f := range r.Fields {
		if f.I18n {
			return true
		}
	}
	return false
}

// missing lists the languages where a translatable field has English text
// but no translation.
func (r *Resource) missing(row Row) []i18n.Lang {
	var out []i18n.Lang
	for _, l := range i18n.Translated {
		for _, f := range r.Fields {
			if f.I18n && strings.TrimSpace(row.Vals[f.Col]) != "" && strings.TrimSpace(row.Vals[l.Col(f.Col)]) == "" {
				out = append(out, l)
				break
			}
		}
	}
	return out
}

// visibilityField is the row's show/hide flag: a `hidden` or (inverted)
// `visible` Bool column, or nil when rows can't be hidden.
func (r *Resource) visibilityField() *Field {
	for i := range r.Fields {
		if f := &r.Fields[i]; f.Kind == Bool && (f.Col == "hidden" || f.Col == "visible") {
			return f
		}
	}
	return nil
}

// shown reports whether row is shown on the site by its show/hide flag.
func (r *Resource) shown(row Row) bool {
	f := r.visibilityField()
	if f == nil {
		return true
	}
	return (row.Vals[f.Col] == "1") == (f.Col == "visible")
}

func (r *Resource) field(col string) *Field {
	for i := range r.Fields {
		if r.Fields[i].Col == col {
			return &r.Fields[i]
		}
	}
	return nil
}

// Resources is the whole admin surface. Column names here are the only
// identifiers ever interpolated into SQL.
var Resources = []*Resource{
	{
		Slug: "ui", Page: "Site", Title: "Site text", Table: "ui_text", PK: "key", NoCreate: true, NoDelete: true, OrderBy: "key",
		List:     []string{"key", "value"},
		Fields:   []Field{{Col: "value", Label: "Text", Kind: Textarea, I18n: true}},
		Describe: describeUIText,
		Group:    groupUIText,
		Anchor:   uiTextAnchor,
		Note:     func(key string) string { return i18n.Defaults[key].Note },
	},
	{
		Slug: "guestbook", Page: "Guestbook", Title: "Notes", Table: "guestbook", NoCreate: true, OrderBy: "id DESC",
		List: []string{"name", "message", "hearts", "hidden", "created_at"},
		Fields: []Field{
			{Col: "name", Label: "Name", Kind: Text},
			{Col: "message", Label: "Message", Kind: Textarea},
			{Col: "tone", Label: "Tone", Kind: Color},
			{Col: "owner_hearted", Label: "Hearted by me", Kind: Bool},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Hide the note without deleting it."},
			{Col: "created_at", Label: "Created at", Kind: DateTime, Hint: "e.g. 2026-12-18T10:00:00Z or 2026-12-18"},
		},
	},
	{
		Slug: "now", Page: "Home", Title: "Now", Table: "now_lines", Ordered: true,
		List: []string{"pos", "text", "link_label", "hidden"},
		Fields: []Field{
			{Col: "text", Label: "Text", Kind: Text, I18n: true},
			{Col: "link_label", Label: "Link label", Kind: Text, Opt: true, I18n: true},
			{Col: "link_href", Label: "Link URL", Kind: URL, Opt: true},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
	{
		Slug: "work", Page: "Home", Title: "Work", Table: "work", Ordered: true,
		List: []string{"pos", "company", "title", "from_date", "to_date", "hidden"},
		Fields: []Field{
			{Col: "company", Label: "Company", Kind: Text},
			{Col: "title", Label: "Title", Kind: Text, I18n: true},
			{Col: "from_date", Label: "From", Kind: Month, Hint: "YYYY-MM, e.g. 2026-10"},
			{Col: "to_date", Label: "To", Kind: Month, Opt: true, Hint: "YYYY-MM. Leave empty for the current role."},
			{Col: "link", Label: "Company URL", Kind: URL, Opt: true},
			{Col: "bullets", Label: "Bullets", Kind: Lines, Opt: true, Hint: "One per line.", I18n: true},
			{Col: "tech", Label: "Tech", Kind: Lines, Opt: true, Hint: "One per line."},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
	{
		Slug: "projects", Page: "Home", Title: "Projects", Table: "projects", Ordered: true,
		List: []string{"pos", "title", "subtitle", "hidden"},
		Fields: []Field{
			{Col: "title", Label: "Title", Kind: Text},
			{Col: "subtitle", Label: "Subtitle", Kind: Text, Opt: true, I18n: true},
			{Col: "description", Label: "Description", Kind: Textarea, Opt: true, I18n: true},
			{Col: "tone", Label: "Tone", Kind: Color},
			{Col: "link", Label: "Live URL", Kind: URL, Opt: true},
			{Col: "github", Label: "Source URL", Kind: URL, Opt: true},
			{Col: "images", Label: "Images", Kind: Images, Upload: "projects", Opt: true, Hint: "Upload screenshots or paste paths, one per line; the first is the card's cover."},
			{Col: "technologies", Label: "Technologies", Kind: Lines, Opt: true, Hint: "One per line; the first 5 show on the card."},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
	{
		Slug: "tech", Page: "Home", Title: "Tech groups", Table: "tech_groups", Ordered: true,
		List: []string{"pos", "title", "visible"},
		Fields: []Field{
			{Col: "slug", Label: "Slug", Kind: Text},
			{Col: "title", Label: "Title", Kind: Text, I18n: true},
			{Col: "blurb", Label: "Blurb", Kind: Text, Opt: true, I18n: true},
			{Col: "items", Label: "Items", Kind: Lines, Opt: true, Hint: "One per line."},
			{Col: "visible", Label: "Visible on the home page", Kind: Bool},
		},
	},
	{
		Slug: "socials", Page: "Home", Title: "Socials", Table: "socials", Ordered: true,
		List: []string{"pos", "label", "slug", "hidden"},
		Fields: []Field{
			{Col: "label", Label: "Label", Kind: Text},
			{Col: "slug", Label: "Short-link slug", Kind: Text, Hint: "Links to links.omareloui.com/<slug>"},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
	{
		Slug: "hobbies", Page: "Personal", Title: "Hobbies", Table: "hobbies", Ordered: true,
		List: []string{"pos", "title", "hidden"},
		Fields: []Field{
			{Col: "title", Label: "Title", Kind: Text, I18n: true},
			{Col: "body", Label: "Body", Kind: Textarea, Opt: true, I18n: true},
			{Col: "tone", Label: "Tone", Kind: Color},
			{Col: "link_label", Label: "Link label", Kind: Text, Opt: true, I18n: true},
			{Col: "link_href", Label: "Link URL", Kind: URL, Opt: true},
			{Col: "images", Label: "Photos", Kind: Images, Upload: "hobbies", Opt: true, Hint: "Upload photos or paste paths, one per line. Empty shows a “photo soon” placeholder."},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
	{
		Slug: "shelf", Page: "Personal", Title: "Shelf", Table: "favorites", Ordered: true, SortScope: "kind", OrderBy: "kind, pos, id",
		List: []string{"kind", "pos", "title", "creator", "hidden"},
		Fields: []Field{
			{Col: "kind", Label: "Kind", Kind: Select, Options: []string{"movie", "game", "book"}},
			{Col: "title", Label: "Title", Kind: Text, I18n: true},
			{Col: "creator", Label: "By", Kind: Text, Opt: true, Hint: "Director, studio or author."},
			{Col: "year", Label: "Year", Kind: Text, Opt: true},
			{Col: "note", Label: "Note", Kind: Text, Opt: true, I18n: true, Hint: "One line on why it stuck."},
			{Col: "cover", Label: "Cover", Kind: Image, Upload: "shelf", Opt: true, Hint: "Upload a cover or paste a path. Uploading replaces the current one."},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
	{
		Slug: "greetings", Page: "Personal", Title: "Greetings", Table: "greetings", Ordered: true,
		List:   []string{"pos", "text", "hidden"},
		Fields: []Field{{Col: "text", Label: "Greeting", Kind: Text}, {Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."}},
	},
	{
		Slug: "languages", Page: "Personal", Title: "Languages", Table: "languages", Ordered: true,
		List: []string{"pos", "name", "level", "pct", "hidden"},
		Fields: []Field{
			{Col: "name", Label: "Name", Kind: Text, I18n: true},
			{Col: "level", Label: "Level", Kind: Text, I18n: true},
			{Col: "pct", Label: "Percent", Kind: Int, Hint: "0–100"},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
	{
		Slug: "setup", Page: "Personal", Title: "Setup", Table: "setup", Ordered: true,
		List: []string{"pos", "key", "value", "hidden"},
		Fields: []Field{
			{Col: "key", Label: "Key", Kind: Text},
			{Col: "value", Label: "Value", Kind: Text},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
	{
		Slug: "routine", Page: "Personal", Title: "Routine", Table: "routine", Ordered: true,
		List: []string{"pos", "time", "what", "hidden"},
		Fields: []Field{
			{Col: "time", Label: "Time", Kind: Text, Hint: "e.g. 07:30"},
			{Col: "what", Label: "What", Kind: Text, I18n: true},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
	{
		Slug: "plans", Page: "Personal", Title: "Plans", Table: "plans", Ordered: true,
		List: []string{"pos", "what", "status", "hidden"},
		Fields: []Field{
			{Col: "what", Label: "What", Kind: Text, I18n: true},
			{Col: "status", Label: "Status", Kind: Select, Options: []string{"done", "ongoing", "planned"}},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
	{
		Slug: "counters", Page: "Personal", Title: "Counters", Table: "counters", Ordered: true,
		List: []string{"pos", "value", "label", "hidden"},
		Fields: []Field{
			{Col: "value", Label: "Value", Kind: Int},
			{Col: "label", Label: "Label", Kind: Text, I18n: true},
			{Col: "suffix", Label: "Suffix", Kind: Text, Opt: true, Hint: "e.g. +"},
			{Col: "raw", Label: "Count up from value − 30 (for years)", Kind: Bool},
			{Col: "hidden", Label: "Hidden", Kind: Bool, Hint: "Keep it, but don't show it on the site."},
		},
	},
}

var bySlug = func() map[string]*Resource {
	m := make(map[string]*Resource, len(Resources))
	for _, r := range Resources {
		m[r.Slug] = r
	}
	return m
}()

// Settings shown on the settings form, in order.
var SettingKeys = []Field{
	{Group: "Profile", Col: "city", Label: "City", Kind: Text, I18n: true},
	{Group: "Profile", Col: "country", Label: "Country", Kind: Text, I18n: true},
	{Group: "Profile", Col: "time_zone", Label: "Time zone", Kind: Text, Hint: "IANA name, e.g. Africa/Cairo"},
	{Group: "Profile", Col: "job_title", Label: "Job title (SEO)", Kind: Text, I18n: true},
	{Group: "Profile", Col: "contact_email", Label: "Contact email", Kind: Text, Opt: true},
	{Group: "Profile", Col: "phone", Label: "Phone", Kind: Text, Opt: true},
	{Group: "Home", Col: "now_updated", Label: "“Now” updated", Kind: Month, Hint: "YYYY-MM, e.g. 2026-12"},
	{Group: "Home", Col: "resume_url", Label: "Resume PDF URL", Kind: URL, Opt: true, Hint: "Fetched hourly and served at /resume."},
	{Group: "Personal", Col: "tinker_images", Label: "Tinkering photos", Kind: Images, Upload: "tinker", Opt: true, Hint: "Personal page's tinkering card. Upload photos or paste paths, one per line; the first shows, clicking opens them all. Empty shows a placeholder."},
	{Group: "Notifications", Col: "notify_email", Label: "Send emails to", Kind: Text, Opt: true, Hint: "Contact form messages and alerts. Empty uses the contact email. Must be an @omareloui.com address while SES is in its sandbox."},
	{Group: "Notifications", Col: "notify_guestbook", Label: "Email me new guestbook notes", Kind: Bool},
	{Group: "Notifications", Col: "notify_admin", Label: "Email me admin alerts", Kind: Bool, Hint: "Logins, lockouts after too many wrong passwords, and database imports or restores."},
	{Group: "Languages", Col: "lang_es_disabled", Label: "Disable Spanish", Kind: Bool, Hint: "/es pages redirect to English and the language drops out of the switcher, hreflang and sitemap. Translations are kept."},
	{Group: "Languages", Col: "lang_ar_disabled", Label: "Disable Arabic", Kind: Bool, Hint: "/ar pages redirect to English and the language drops out of the switcher, hreflang and sitemap. Translations are kept."},
}

// VisibilityKeys is the visibility form: one checkbox per hideable tile,
// grouped by page, plus the switch for the whole personal page.
var VisibilityKeys = func() []Field {
	var out []Field
	for _, page := range []string{"Home", "Personal", "Site"} {
		if page == "Personal" {
			out = append(out, Field{Group: page, Col: "personal_disabled", Label: "Hide the whole personal page", Kind: Bool, Hint: "/personal returns 404 and every link to it disappears."})
		}
		for _, t := range content.Tiles {
			if t.Page == page {
				out = append(out, Field{Group: page, Col: content.HideKey(t.Key), Label: "Hide " + strings.ToLower(t.Label[:1]) + t.Label[1:], Kind: Bool, Hint: t.Hint})
			}
		}
	}
	return out
}()

// FieldGroup is one fieldset of the settings form.
type FieldGroup struct {
	Name   string
	Fields []Field
}

// fieldGroups splits fields by Group, in order of first appearance.
func fieldGroups(fields []Field) []FieldGroup {
	var out []FieldGroup
	for _, f := range fields {
		if n := len(out); n > 0 && out[n-1].Name == f.Group {
			out[n-1].Fields = append(out[n-1].Fields, f)
			continue
		}
		out = append(out, FieldGroup{Name: f.Group, Fields: []Field{f}})
	}
	return out
}

// Pages is the admin menu's order: one group per public page, then the
// site-wide tools.
var Pages = []string{"Home", "Personal", "Guestbook", "Site"}

// NavGroup is one heading of the admin menu. TextURL links to the page's
// copy in the site-text list ("" when it has none).
type NavGroup struct {
	Name    string
	Links   []NavLink
	TextURL string
}

type NavLink struct {
	Title, URL, Slug string
}

// Nav is the admin menu, built once from Pages and Resources.
var Nav = func() []NavGroup {
	text := map[string]bool{}
	for _, p := range i18n.Layout {
		text[p.Name] = true
	}
	var out []NavGroup
	for _, page := range Pages {
		g := NavGroup{Name: page}
		if page != "Site" && text[page] {
			g.TextURL = "/admin/ui#" + anchor(page)
		}
		if page == "Site" {
			g.Links = append(g.Links, NavLink{Title: "Settings", URL: "/admin/settings", Slug: "settings"})
			g.Links = append(g.Links, NavLink{Title: "Visibility", URL: "/admin/visibility", Slug: "visibility"})
			g.Links = append(g.Links, NavLink{Title: "Social preview", URL: "/admin/social", Slug: "social"})
		}
		for _, r := range Resources {
			if r.Page == page {
				g.Links = append(g.Links, NavLink{Title: r.Title, URL: "/admin/" + r.Slug, Slug: r.Slug})
			}
		}
		if page == "Site" {
			g.Links = append(g.Links, NavLink{Title: "Backup", URL: "/admin/backup", Slug: "backup"})
		}
		out = append(out, g)
	}
	return out
}()

// describeUIText explains a site-copy key on its edit page.
func describeUIText(key string) string {
	d, ok := i18n.Defaults[key]
	if !ok {
		return "No longer used by the site."
	}
	help := "Built-in English: " + d.EN
	if d.Note != "" {
		help = d.Note + ". " + help
	}
	return help
}

// groupUIText orders site-copy rows by i18n.Layout. Rows the layout doesn't
// know (keys the site no longer uses) go last.
func groupUIText(rows []Row) []RowPage {
	byKey := make(map[string]Row, len(rows))
	for _, r := range rows {
		byKey[r.ID] = r
	}
	var out []RowPage
	for _, p := range i18n.Layout {
		page := RowPage{Name: p.Name, Anchor: anchor(p.Name)}
		for _, s := range p.Sections {
			sec := RowSection{Name: s.Name, Anchor: page.Anchor + "-" + anchor(s.Name)}
			for _, k := range s.Keys {
				if r, ok := byKey[k]; ok {
					sec.Rows = append(sec.Rows, r)
					delete(byKey, k)
				}
			}
			if len(sec.Rows) > 0 {
				page.Sections = append(page.Sections, sec)
			}
		}
		if len(page.Sections) > 0 {
			out = append(out, page)
		}
	}
	if len(byKey) > 0 {
		sec := RowSection{Name: "No longer used by the site", Anchor: "unused-keys"}
		for _, r := range rows { // keep the query's order
			if _, ok := byKey[r.ID]; ok {
				sec.Rows = append(sec.Rows, r)
			}
		}
		out = append(out, RowPage{Name: "Unused", Anchor: "unused", Sections: []RowSection{sec}})
	}
	return out
}

// uiTextAnchor is the id of the list section holding key.
func uiTextAnchor(key string) string {
	for _, p := range i18n.Layout {
		for _, s := range p.Sections {
			if slices.Contains(s.Keys, key) {
				return anchor(p.Name) + "-" + anchor(s.Name)
			}
		}
	}
	return ""
}

// anchor turns a heading into an id: "Side projects" -> "side-projects".
func anchor(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if ('a' <= r && r <= 'z') || ('0' <= r && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		} else {
			dash = true
		}
	}
	return b.String()
}
