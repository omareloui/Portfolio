package admin

import (
	"strings"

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
}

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
	Slug     string
	Title    string
	Table    string
	PK       string // primary key column (default "id", an integer)
	Fields   []Field
	List     []string // columns shown in the list view
	Ordered  bool     // has a `pos` column
	NoCreate bool
	NoDelete bool
	OrderBy  string
	// Describe returns extra help for a row's edit page (optional).
	Describe func(id string) string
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
		Slug: "ui", Title: "Site text", Table: "ui_text", PK: "key", NoCreate: true, NoDelete: true, OrderBy: "key",
		List:     []string{"key", "value"},
		Fields:   []Field{{Col: "value", Label: "Text", Kind: Textarea, I18n: true}},
		Describe: describeUIText,
	},
	{
		Slug: "guestbook", Title: "Guestbook", Table: "guestbook", NoCreate: true, OrderBy: "id DESC",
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
		Slug: "now", Title: "Now", Table: "now_lines", Ordered: true,
		List: []string{"pos", "text", "link_label"},
		Fields: []Field{
			{Col: "text", Label: "Text", Kind: Text, I18n: true},
			{Col: "link_label", Label: "Link label", Kind: Text, Opt: true, I18n: true},
			{Col: "link_href", Label: "Link URL", Kind: URL, Opt: true},
		},
	},
	{
		Slug: "work", Title: "Work", Table: "work", Ordered: true,
		List: []string{"pos", "company", "title", "from_date", "to_date"},
		Fields: []Field{
			{Col: "company", Label: "Company", Kind: Text},
			{Col: "title", Label: "Title", Kind: Text, I18n: true},
			{Col: "from_date", Label: "From", Kind: Month, Hint: "YYYY-MM, e.g. 2026-10"},
			{Col: "to_date", Label: "To", Kind: Month, Opt: true, Hint: "YYYY-MM. Leave empty for the current role."},
			{Col: "link", Label: "Company URL", Kind: URL, Opt: true},
			{Col: "bullets", Label: "Bullets", Kind: Lines, Opt: true, Hint: "One per line.", I18n: true},
			{Col: "tech", Label: "Tech", Kind: Lines, Opt: true, Hint: "One per line."},
		},
	},
	{
		Slug: "projects", Title: "Projects", Table: "projects", Ordered: true,
		List: []string{"pos", "title", "subtitle"},
		Fields: []Field{
			{Col: "title", Label: "Title", Kind: Text},
			{Col: "subtitle", Label: "Subtitle", Kind: Text, Opt: true, I18n: true},
			{Col: "description", Label: "Description", Kind: Textarea, Opt: true, I18n: true},
			{Col: "tone", Label: "Tone", Kind: Color},
			{Col: "link", Label: "Live URL", Kind: URL, Opt: true},
			{Col: "github", Label: "Source URL", Kind: URL, Opt: true},
			{Col: "images", Label: "Images", Kind: Lines, Opt: true, Hint: "One path per line, e.g. /images/projects/x/01.webp"},
			{Col: "technologies", Label: "Technologies", Kind: Lines, Opt: true, Hint: "One per line; the first 5 show on the card."},
		},
	},
	{
		Slug: "tech", Title: "Tech groups", Table: "tech_groups", Ordered: true,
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
		Slug: "socials", Title: "Socials", Table: "socials", Ordered: true,
		List: []string{"pos", "label", "slug"},
		Fields: []Field{
			{Col: "label", Label: "Label", Kind: Text},
			{Col: "slug", Label: "Short-link slug", Kind: Text, Hint: "Links to links.omareloui.com/<slug>"},
		},
	},
	{
		Slug: "hobbies", Title: "Hobbies", Table: "hobbies", Ordered: true,
		List: []string{"pos", "title"},
		Fields: []Field{
			{Col: "title", Label: "Title", Kind: Text, I18n: true},
			{Col: "body", Label: "Body", Kind: Textarea, Opt: true, I18n: true},
			{Col: "tone", Label: "Tone", Kind: Color},
			{Col: "link_label", Label: "Link label", Kind: Text, Opt: true, I18n: true},
			{Col: "link_href", Label: "Link URL", Kind: URL, Opt: true},
			{Col: "images", Label: "Photos", Kind: Lines, Opt: true, Hint: "One path per line, e.g. /images/hobbies/leather/01.webp. Empty shows a “photo soon” placeholder."},
		},
	},
	{
		Slug: "shelf", Title: "Shelf", Table: "favorites", Ordered: true, OrderBy: "kind, pos, id",
		List: []string{"kind", "pos", "title", "creator"},
		Fields: []Field{
			{Col: "kind", Label: "Kind", Kind: Select, Options: []string{"movie", "game", "book"}},
			{Col: "title", Label: "Title", Kind: Text, I18n: true},
			{Col: "creator", Label: "By", Kind: Text, Opt: true, Hint: "Director, studio or author."},
			{Col: "year", Label: "Year", Kind: Text, Opt: true},
			{Col: "note", Label: "Note", Kind: Text, Opt: true, I18n: true, Hint: "One line on why it stuck."},
			{Col: "cover", Label: "Cover", Kind: URL, Opt: true, Hint: "e.g. /images/shelf/dune.webp"},
		},
	},
	{
		Slug: "greetings", Title: "Greetings", Table: "greetings", Ordered: true,
		List:   []string{"pos", "text"},
		Fields: []Field{{Col: "text", Label: "Greeting", Kind: Text}},
	},
	{
		Slug: "languages", Title: "Languages", Table: "languages", Ordered: true,
		List: []string{"pos", "name", "level", "pct"},
		Fields: []Field{
			{Col: "name", Label: "Name", Kind: Text, I18n: true},
			{Col: "level", Label: "Level", Kind: Text, I18n: true},
			{Col: "pct", Label: "Percent", Kind: Int, Hint: "0–100"},
		},
	},
	{
		Slug: "setup", Title: "Setup", Table: "setup", Ordered: true,
		List: []string{"pos", "key", "value"},
		Fields: []Field{
			{Col: "key", Label: "Key", Kind: Text},
			{Col: "value", Label: "Value", Kind: Text},
		},
	},
	{
		Slug: "routine", Title: "Routine", Table: "routine", Ordered: true,
		List: []string{"pos", "time", "what"},
		Fields: []Field{
			{Col: "time", Label: "Time", Kind: Text, Hint: "e.g. 07:30"},
			{Col: "what", Label: "What", Kind: Text, I18n: true},
		},
	},
	{
		Slug: "plans", Title: "Plans", Table: "plans", Ordered: true,
		List: []string{"pos", "what", "status"},
		Fields: []Field{
			{Col: "what", Label: "What", Kind: Text, I18n: true},
			{Col: "status", Label: "Status", Kind: Select, Options: []string{"done", "ongoing", "planned"}},
		},
	},
	{
		Slug: "counters", Title: "Counters", Table: "counters", Ordered: true,
		List: []string{"pos", "value", "label"},
		Fields: []Field{
			{Col: "value", Label: "Value", Kind: Int},
			{Col: "label", Label: "Label", Kind: Text, I18n: true},
			{Col: "suffix", Label: "Suffix", Kind: Text, Opt: true, Hint: "e.g. +"},
			{Col: "raw", Label: "Count up from value − 30 (for years)", Kind: Bool},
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
	{Col: "now_updated", Label: "“Now” updated", Kind: Month, Hint: "YYYY-MM, e.g. 2026-12"},
	{Col: "city", Label: "City", Kind: Text, I18n: true},
	{Col: "country", Label: "Country", Kind: Text, I18n: true},
	{Col: "time_zone", Label: "Time zone", Kind: Text, Hint: "IANA name, e.g. Africa/Cairo"},
	{Col: "job_title", Label: "Job title (SEO)", Kind: Text, I18n: true},
	{Col: "contact_email", Label: "Contact email", Kind: Text, Opt: true},
	{Col: "phone", Label: "Phone", Kind: Text, Opt: true},
	{Col: "resume_url", Label: "Resume PDF URL", Kind: URL, Opt: true, Hint: "Fetched hourly and served at /resume."},
	{Col: "tinker_images", Label: "Tinkering photos", Kind: Lines, Opt: true, Hint: "Personal page's tinkering card. One path per line, e.g. /images/tinker/voyager-01.webp; the first shows, clicking opens them all. Empty shows a placeholder."},
	{Col: "personal_disabled", Label: "Hide personal page", Kind: Bool, Hint: "/personal returns 404 and every link to it disappears."},
	{Col: "lang_es_disabled", Label: "Disable Spanish", Kind: Bool, Hint: "/es pages redirect to English and the language drops out of the switcher, hreflang and sitemap. Translations are kept."},
	{Col: "lang_ar_disabled", Label: "Disable Arabic", Kind: Bool, Hint: "/ar pages redirect to English and the language drops out of the switcher, hreflang and sitemap. Translations are kept."},
}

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
