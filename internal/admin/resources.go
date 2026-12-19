package admin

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
)

type Field struct {
	Col     string // column name (trusted: never comes from the request)
	Label   string
	Kind    string
	Options []string
	Hint    string
	Opt     bool // may be empty
}

type Resource struct {
	Slug     string
	Title    string
	Table    string
	Fields   []Field
	List     []string // columns shown in the list view
	Ordered  bool     // has a `pos` column
	NoCreate bool
	OrderBy  string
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
			{Col: "text", Label: "Text", Kind: Text},
			{Col: "link_label", Label: "Link label", Kind: Text, Opt: true},
			{Col: "link_href", Label: "Link URL", Kind: URL, Opt: true},
		},
	},
	{
		Slug: "work", Title: "Work", Table: "work", Ordered: true,
		List: []string{"pos", "company", "title", "from_date", "to_date"},
		Fields: []Field{
			{Col: "company", Label: "Company", Kind: Text},
			{Col: "title", Label: "Title", Kind: Text},
			{Col: "from_date", Label: "From", Kind: Text, Hint: "e.g. Oct 2026"},
			{Col: "to_date", Label: "To", Kind: Text, Opt: true, Hint: "Leave empty for the current role."},
			{Col: "link", Label: "Company URL", Kind: URL, Opt: true},
			{Col: "bullets", Label: "Bullets", Kind: Lines, Opt: true, Hint: "One per line."},
			{Col: "tech", Label: "Tech", Kind: Lines, Opt: true, Hint: "One per line."},
		},
	},
	{
		Slug: "projects", Title: "Projects", Table: "projects", Ordered: true,
		List: []string{"pos", "title", "subtitle"},
		Fields: []Field{
			{Col: "title", Label: "Title", Kind: Text},
			{Col: "subtitle", Label: "Subtitle", Kind: Text, Opt: true},
			{Col: "description", Label: "Description", Kind: Textarea, Opt: true},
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
			{Col: "title", Label: "Title", Kind: Text},
			{Col: "blurb", Label: "Blurb", Kind: Text, Opt: true},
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
			{Col: "title", Label: "Title", Kind: Text},
			{Col: "body", Label: "Body", Kind: Textarea, Opt: true},
			{Col: "tone", Label: "Tone", Kind: Color},
			{Col: "link_label", Label: "Link label", Kind: Text, Opt: true},
			{Col: "link_href", Label: "Link URL", Kind: URL, Opt: true},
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
			{Col: "name", Label: "Name", Kind: Text},
			{Col: "level", Label: "Level", Kind: Text},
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
			{Col: "what", Label: "What", Kind: Text},
		},
	},
	{
		Slug: "plans", Title: "Plans", Table: "plans", Ordered: true,
		List: []string{"pos", "what", "status"},
		Fields: []Field{
			{Col: "what", Label: "What", Kind: Text},
			{Col: "status", Label: "Status", Kind: Select, Options: []string{"done", "ongoing", "planned"}},
		},
	},
	{
		Slug: "counters", Title: "Counters", Table: "counters", Ordered: true,
		List: []string{"pos", "value", "label"},
		Fields: []Field{
			{Col: "value", Label: "Value", Kind: Int},
			{Col: "label", Label: "Label", Kind: Text},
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
	{Col: "now_updated", Label: "“Now” updated", Kind: Text, Hint: "e.g. Dec 2026"},
	{Col: "city", Label: "City", Kind: Text},
	{Col: "country", Label: "Country", Kind: Text},
	{Col: "time_zone", Label: "Time zone", Kind: Text, Hint: "IANA name, e.g. Africa/Cairo"},
	{Col: "job_title", Label: "Job title (SEO)", Kind: Text},
	{Col: "contact_email", Label: "Contact email", Kind: Text, Opt: true},
	{Col: "phone", Label: "Phone", Kind: Text, Opt: true},
	{Col: "resume_url", Label: "Resume PDF URL", Kind: URL, Opt: true, Hint: "Fetched hourly and served at /resume."},
	{Col: "personal_disabled", Label: "Hide personal page", Kind: Bool, Hint: "/personal returns 404 and every link to it disappears."},
}
