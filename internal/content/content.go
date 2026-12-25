// Package content loads every piece of page data from SQLite into immutable
// Snapshots, one per language. Pages render from the snapshot only, so request
// handlers never touch the database. A new snapshot is built after each write.
package content

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/omareloui/portfolio/internal/db"
	"github.com/omareloui/portfolio/internal/i18n"
)

type Settings struct {
	NowUpdated   string
	City         string
	Country      string
	TimeZone     string
	ResumeURL    string
	ContactEmail string
	Phone        string
	JobTitle     string
	// NotifyEmail receives the site's emails ("" falls back to ContactEmail).
	NotifyEmail     string
	NotifyGuestbook bool // email on each new guestbook note
	NotifyAdmin     bool // email on admin logins, lockouts and restores
	// PersonalDisabled takes /personal offline and hides links to it.
	PersonalDisabled bool
	// Hidden holds the tiles (Tiles keys) turned off from the admin.
	Hidden map[string]bool
	// TinkerImages are the photos on the personal page's tinkering card.
	TinkerImages []string
	// OGImage is the social preview image ("" uses the built-in one).
	OGImage string
	// Langs lists the languages served, English first. Translations of a
	// disabled language stay in the DB but its pages go offline.
	Langs []i18n.Lang
}

// LangEnabled reports whether pages in l are served.
func (s Settings) LangEnabled(l i18n.Lang) bool {
	return slices.Contains(s.Langs, l)
}

// MailTo is where the site's emails go: NotifyEmail, else ContactEmail.
func (s Settings) MailTo() string {
	if s.NotifyEmail != "" {
		return s.NotifyEmail
	}
	return s.ContactEmail
}

// Shown reports whether a tile (a Tiles key) is on.
func (s Settings) Shown(tile string) bool { return !s.Hidden[tile] }

// Tile is a piece of the public site that can be hidden from the admin.
// Page groups it in the admin; Hint says what else disappears with it.
type Tile struct{ Key, Page, Label, Hint string }

// Tiles lists every hideable tile, in page order. Hiding one stores
// HideKey(key) = "1" in settings.
var Tiles = []Tile{
	{Key: "now", Page: "Home", Label: "Now"},
	{Key: "clock", Page: "Home", Label: "Local time"},
	{Key: "resume", Page: "Home", Label: "Resume", Hint: "Also drops the header link; /resume and /cv return 404."},
	{Key: "stack_marquee", Page: "Home", Label: "Tech marquee"},
	{Key: "work", Page: "Home", Label: "Work experience"},
	{Key: "projects", Page: "Home", Label: "Projects"},
	{Key: "stack", Page: "Home", Label: "Tech stack"},
	{Key: "contact", Page: "Home", Label: "Contact", Hint: "Also drops the hero's “get in touch” button."},
	{Key: "contact_form", Page: "Home", Label: "Contact form", Hint: "The message form on the contact card; POST /contact returns 404."},
	{Key: "hobbies", Page: "Personal", Label: "Hobbies"},
	{Key: "greetings", Page: "Personal", Label: "Greetings", Hint: "The typed greeting in the hero and the marquee."},
	{Key: "setup", Page: "Personal", Label: "Setup"},
	{Key: "languages", Page: "Personal", Label: "Languages"},
	{Key: "tinker", Page: "Personal", Label: "Tinkering"},
	{Key: "routine", Page: "Personal", Label: "Daily routine"},
	{Key: "plans", Page: "Personal", Label: "Plans"},
	{Key: "shelf", Page: "Personal", Label: "Shelf"},
	{Key: "counters", Page: "Personal", Label: "Numbers"},
	{Key: "guestbook", Page: "Site", Label: "Guestbook", Hint: "/guestbook returns 404, signing and hearts stop, and its header, footer and card links disappear."},
	{Key: "paint", Page: "Site", Label: "Accent picker", Hint: "The “paint” tile on the home and personal pages."},
}

// HideKey is the settings key that hides a tile.
func HideKey(tile string) string { return "hide_" + tile }

// LangDisabledKey is the settings key that takes a translation offline.
func LangDisabledKey(l i18n.Lang) string { return "lang_" + string(l) + "_disabled" }

type Link struct {
	Label string
	Href  string
}

type Social struct {
	Label string
	Href  string
}

type NowLine struct {
	Text string
	Link *Link
}

type Work struct {
	From, To       string
	Title, Company string
	Link, LinkHost string
	Bullets, Tech  []string
}

type Project struct {
	Title, Subtitle, Description string
	Tone                         string
	Link, GitHub                 string
	Images                       []string
	Tech                         []string
}

type TechGroup struct {
	Title, Blurb string
	Items        []string
}

type Hobby struct {
	Title, Body, Tone string
	Link              *Link
	Images            []string
}

// ShelfKinds orders the personal page's shelf tabs.
var ShelfKinds = []string{"movie", "game", "book"}

type Favorite struct {
	Title, Creator, Year, Note, Cover string
}

// Shelf is one tab of favourites; Kind is one of ShelfKinds.
type Shelf struct {
	Kind  string
	Items []Favorite
}

type Language struct {
	Name, Level string
	Pct         int
	Filled      int // of 20 pixel cells
}

type KV struct{ Key, Value string }

type Routine struct{ Time, What string }

type Plan struct{ What, Status string }

type Counter struct {
	Value  int64
	Label  string
	Raw    bool
	Suffix string
}

type Note struct {
	ID           int64
	Name         string
	Message      string
	Tone         string
	Date         string // YYYY-MM-DD
	Hearts       int64
	OwnerHearted bool
}

type Snapshot struct {
	Lang          i18n.Lang
	UI            map[string]string // site copy in Lang; use T
	Settings      Settings
	Socials       []Social
	Now           []NowLine
	Work          []Work
	Projects      []Project
	TechGroups    []TechGroup // visible groups only
	MarqueeItems  []string
	Greetings     []string
	GreetingsJSON string
	Hobbies       []Hobby
	Shelves       []Shelf // one per ShelfKinds entry, possibly empty
	Languages     []Language
	Setup         []KV
	Routine       []Routine
	Plans         []Plan
	Counters      []Counter
	Notes         []Note
	QuoteCount    int64
}

// LinksURL builds a tracked short link on links.omareloui.com.
func LinksURL(slug string) string {
	return "https://links.omareloui.com/" + url.PathEscape(slug) + "?s=portfolio"
}

// Lines splits a one-item-per-line column, dropping blanks.
func Lines(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	out := parts[:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func optLink(label, href string) *Link {
	if href == "" {
		return nil
	}
	if label == "" {
		label = href
	}
	return &Link{Label: label, Href: href}
}

// Snapshots holds one snapshot per language.
type Snapshots map[i18n.Lang]*Snapshot

// T returns the site copy for key in the snapshot's language: the admin's
// value, else the built-in default, else the key itself.
func (s *Snapshot) T(key string) string {
	if v, ok := s.UI[key]; ok {
		return v
	}
	if d, ok := i18n.Defaults[key]; ok {
		return d.Get(s.Lang)
	}
	return key
}

// Tf is T with {placeholders} filled: Tf("gb.chars_left", "n", "3").
func (s *Snapshot) Tf(key string, kv ...string) string {
	return i18n.Format(s.T(key), kv...)
}

// rows is everything read from the database, before localization.
type rows struct {
	settings []db.Setting
	ui       []db.UiText
	socials  []db.Social
	now      []db.NowLine
	work     []db.Work
	projects []db.Project
	groups   []db.TechGroup
	greet    []db.Greeting
	hobbies  []db.Hobby
	favs     []db.Favorite
	langs    []db.Language
	setup    []db.Setup
	routine  []db.Routine
	plans    []db.Plan
	counters []db.Counter
	notes    []db.ListGuestbookRow
	quotes   int64
}

func read(ctx context.Context, q *db.Queries) (*rows, error) {
	var r rows
	var err error
	wrap := func(what string, err error) error { return fmt.Errorf("load %s: %w", what, err) }
	if r.settings, err = q.ListSettings(ctx); err != nil {
		return nil, wrap("settings", err)
	}
	if r.ui, err = q.ListUIText(ctx); err != nil {
		return nil, wrap("ui text", err)
	}
	if r.socials, err = q.ListSocials(ctx); err != nil {
		return nil, wrap("socials", err)
	}
	if r.now, err = q.ListNowLines(ctx); err != nil {
		return nil, wrap("now", err)
	}
	if r.work, err = q.ListWork(ctx); err != nil {
		return nil, wrap("work", err)
	}
	if r.projects, err = q.ListProjects(ctx); err != nil {
		return nil, wrap("projects", err)
	}
	if r.groups, err = q.ListTechGroups(ctx); err != nil {
		return nil, wrap("tech groups", err)
	}
	if r.greet, err = q.ListGreetings(ctx); err != nil {
		return nil, wrap("greetings", err)
	}
	if r.hobbies, err = q.ListHobbies(ctx); err != nil {
		return nil, wrap("hobbies", err)
	}
	if r.favs, err = q.ListFavorites(ctx); err != nil {
		return nil, wrap("favorites", err)
	}
	if r.langs, err = q.ListLanguages(ctx); err != nil {
		return nil, wrap("languages", err)
	}
	if r.setup, err = q.ListSetup(ctx); err != nil {
		return nil, wrap("setup", err)
	}
	if r.routine, err = q.ListRoutine(ctx); err != nil {
		return nil, wrap("routine", err)
	}
	if r.plans, err = q.ListPlans(ctx); err != nil {
		return nil, wrap("plans", err)
	}
	if r.counters, err = q.ListCounters(ctx); err != nil {
		return nil, wrap("counters", err)
	}
	if r.notes, err = q.ListGuestbook(ctx); err != nil {
		return nil, wrap("guestbook", err)
	}
	if r.quotes, err = q.CountQuotes(ctx); err != nil {
		return nil, wrap("quotes", err)
	}
	return &r, nil
}

// Load reads every table and builds a fresh snapshot per language.
func Load(ctx context.Context, q *db.Queries) (Snapshots, error) {
	r, err := read(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make(Snapshots, len(i18n.All))
	for _, l := range i18n.All {
		out[l] = r.localize(l)
	}
	return out, nil
}

func (r *rows) localize(l i18n.Lang) *Snapshot {
	s := &Snapshot{Lang: l, UI: make(map[string]string, len(r.ui))}
	pick := func(en, es, ar string) string { return i18n.Pick(l, en, es, ar) }

	for _, t := range r.ui {
		s.UI[t.Key] = pick(t.Value, t.ValueEs, t.ValueAr)
	}

	for _, kv := range r.settings {
		v := pick(kv.Value, kv.ValueEs, kv.ValueAr)
		switch kv.Key {
		case "now_updated":
			s.Settings.NowUpdated = i18n.FormatMonth(l, kv.Value)
		case "city":
			s.Settings.City = v
		case "country":
			s.Settings.Country = v
		case "time_zone":
			s.Settings.TimeZone = kv.Value
		case "resume_url":
			s.Settings.ResumeURL = kv.Value
		case "contact_email":
			s.Settings.ContactEmail = kv.Value
		case "phone":
			s.Settings.Phone = kv.Value
		case "job_title":
			s.Settings.JobTitle = v
		case "notify_email":
			s.Settings.NotifyEmail = strings.TrimSpace(kv.Value)
		case "notify_guestbook":
			s.Settings.NotifyGuestbook = kv.Value == "1"
		case "notify_admin":
			s.Settings.NotifyAdmin = kv.Value == "1"
		case "personal_disabled":
			s.Settings.PersonalDisabled = kv.Value == "1"
		case "tinker_images":
			s.Settings.TinkerImages = Lines(kv.Value)
		case "og_image":
			s.Settings.OGImage = strings.TrimSpace(kv.Value)
		}
	}
	off := make(map[string]bool, len(r.settings))
	for _, kv := range r.settings {
		off[kv.Key] = kv.Value == "1"
	}
	s.Settings.Hidden = make(map[string]bool)
	for _, t := range Tiles {
		if off[HideKey(t.Key)] {
			s.Settings.Hidden[t.Key] = true
		}
	}
	s.Settings.Langs = []i18n.Lang{i18n.EN}
	for _, tl := range i18n.Translated {
		if !off[LangDisabledKey(tl)] {
			s.Settings.Langs = append(s.Settings.Langs, tl)
		}
	}
	if s.Settings.TimeZone == "" {
		s.Settings.TimeZone = "UTC"
	}

	for _, x := range r.socials {
		if x.Hidden != 0 {
			continue
		}
		s.Socials = append(s.Socials, Social{Label: x.Label, Href: LinksURL(x.Slug)})
	}

	for _, x := range r.now {
		if x.Hidden != 0 {
			continue
		}
		s.Now = append(s.Now, NowLine{
			Text: pick(x.Text, x.TextEs, x.TextAr),
			Link: optLink(pick(x.LinkLabel, x.LinkLabelEs, x.LinkLabelAr), x.LinkHref),
		})
	}

	for _, x := range r.work {
		if x.Hidden != 0 {
			continue
		}
		w := Work{
			From: i18n.FormatMonth(l, x.FromDate), To: i18n.FormatMonth(l, x.ToDate),
			Title: pick(x.Title, x.TitleEs, x.TitleAr), Company: x.Company, Link: x.Link,
			Bullets: Lines(pick(x.Bullets, x.BulletsEs, x.BulletsAr)), Tech: Lines(x.Tech),
		}
		if u, err := url.Parse(x.Link); err == nil && u.Host != "" {
			w.LinkHost = strings.TrimPrefix(u.Hostname(), "www.")
		}
		s.Work = append(s.Work, w)
	}

	for _, x := range r.projects {
		if x.Hidden != 0 {
			continue
		}
		s.Projects = append(s.Projects, Project{
			Title: x.Title, Subtitle: pick(x.Subtitle, x.SubtitleEs, x.SubtitleAr),
			Description: pick(x.Description, x.DescriptionEs, x.DescriptionAr), Tone: x.Tone,
			Link: x.Link, GitHub: x.Github, Images: Lines(x.Images), Tech: Lines(x.Technologies),
		})
	}

	for _, x := range r.groups {
		if x.Visible == 0 {
			continue
		}
		g := TechGroup{Title: pick(x.Title, x.TitleEs, x.TitleAr), Blurb: pick(x.Blurb, x.BlurbEs, x.BlurbAr), Items: Lines(x.Items)}
		s.TechGroups = append(s.TechGroups, g)
		for _, it := range g.Items {
			if len(s.MarqueeItems) < 40 {
				s.MarqueeItems = append(s.MarqueeItems, it)
			}
		}
	}

	for _, x := range r.greet {
		if x.Hidden != 0 {
			continue
		}
		s.Greetings = append(s.Greetings, x.Text)
	}
	gj, _ := json.Marshal(s.Greetings)
	s.GreetingsJSON = string(gj)

	for _, x := range r.hobbies {
		if x.Hidden != 0 {
			continue
		}
		s.Hobbies = append(s.Hobbies, Hobby{
			Title: pick(x.Title, x.TitleEs, x.TitleAr), Body: pick(x.Body, x.BodyEs, x.BodyAr), Tone: x.Tone,
			Link:   optLink(pick(x.LinkLabel, x.LinkLabelEs, x.LinkLabelAr), x.LinkHref),
			Images: Lines(x.Images),
		})
	}

	for _, k := range ShelfKinds {
		sh := Shelf{Kind: k}
		for _, x := range r.favs {
			if x.Kind == k && x.Hidden == 0 {
				sh.Items = append(sh.Items, Favorite{
					Title: pick(x.Title, x.TitleEs, x.TitleAr), Creator: x.Creator, Year: x.Year,
					Note: pick(x.Note, x.NoteEs, x.NoteAr), Cover: x.Cover,
				})
			}
		}
		s.Shelves = append(s.Shelves, sh)
	}

	for _, x := range r.langs {
		if x.Hidden != 0 {
			continue
		}
		pct := int(x.Pct)
		s.Languages = append(s.Languages, Language{
			Name: pick(x.Name, x.NameEs, x.NameAr), Level: pick(x.Level, x.LevelEs, x.LevelAr),
			Pct: pct, Filled: (pct*20 + 50) / 100,
		})
	}

	for _, x := range r.setup {
		if x.Hidden != 0 {
			continue
		}
		s.Setup = append(s.Setup, KV{Key: x.Key, Value: x.Value})
	}

	for _, x := range r.routine {
		if x.Hidden != 0 {
			continue
		}
		s.Routine = append(s.Routine, Routine{Time: x.Time, What: pick(x.What, x.WhatEs, x.WhatAr)})
	}

	for _, x := range r.plans {
		if x.Hidden != 0 {
			continue
		}
		s.Plans = append(s.Plans, Plan{What: pick(x.What, x.WhatEs, x.WhatAr), Status: x.Status})
	}

	for _, x := range r.counters {
		if x.Hidden != 0 {
			continue
		}
		s.Counters = append(s.Counters, Counter{Value: x.Value, Label: pick(x.Label, x.LabelEs, x.LabelAr), Raw: x.Raw != 0, Suffix: x.Suffix})
	}

	for _, x := range r.notes {
		date := x.CreatedAt
		if len(date) >= 10 {
			date = date[:10]
		}
		s.Notes = append(s.Notes, Note{
			ID: x.ID, Name: x.Name, Message: x.Message, Tone: x.Tone, Date: date,
			Hearts: x.Hearts, OwnerHearted: x.OwnerHearted != 0,
		})
	}

	s.QuoteCount = r.quotes
	return s
}

// Store holds the current snapshot and notifies listeners when it changes.
type Store struct {
	q   *db.Queries
	cur atomic.Pointer[Snapshots]

	mu        sync.Mutex // serializes reloads
	listeners []func(Snapshots)
}

func NewStore(ctx context.Context, q *db.Queries) (*Store, error) {
	st := &Store{q: q}
	snap, err := Load(ctx, q)
	if err != nil {
		return nil, err
	}
	st.cur.Store(&snap)
	return st, nil
}

// Get returns the current snapshot for a language.
func (st *Store) Get(l i18n.Lang) *Snapshot {
	all := *st.cur.Load()
	if s, ok := all[l]; ok {
		return s
	}
	return all[i18n.EN]
}

// All returns the current snapshots of every language.
func (st *Store) All() Snapshots { return *st.cur.Load() }

// OnChange registers fn to run (synchronously) after every reload.
func (st *Store) OnChange(fn func(Snapshots)) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.listeners = append(st.listeners, fn)
}

// Reload rebuilds the snapshot from the database and swaps it in.
func (st *Store) Reload(ctx context.Context) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	snap, err := Load(ctx, st.q)
	if err != nil {
		return err
	}
	st.cur.Store(&snap)
	for _, fn := range st.listeners {
		fn(snap)
	}
	return nil
}
