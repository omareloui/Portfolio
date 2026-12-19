// Package content loads every piece of page data from SQLite into one
// immutable Snapshot. Pages render from the snapshot only, so request
// handlers never touch the database. A new snapshot is built after each write.
package content

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/omareloui/portfolio/internal/db"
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
	// PersonalDisabled takes /personal offline and hides links to it.
	PersonalDisabled bool
}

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

// Load reads every table and builds a fresh snapshot.
func Load(ctx context.Context, q *db.Queries) (*Snapshot, error) {
	s := &Snapshot{}
	wrap := func(what string, err error) error { return fmt.Errorf("load %s: %w", what, err) }

	settings, err := q.ListSettings(ctx)
	if err != nil {
		return nil, wrap("settings", err)
	}
	for _, kv := range settings {
		switch kv.Key {
		case "now_updated":
			s.Settings.NowUpdated = kv.Value
		case "city":
			s.Settings.City = kv.Value
		case "country":
			s.Settings.Country = kv.Value
		case "time_zone":
			s.Settings.TimeZone = kv.Value
		case "resume_url":
			s.Settings.ResumeURL = kv.Value
		case "contact_email":
			s.Settings.ContactEmail = kv.Value
		case "phone":
			s.Settings.Phone = kv.Value
		case "job_title":
			s.Settings.JobTitle = kv.Value
		case "personal_disabled":
			s.Settings.PersonalDisabled = kv.Value == "1"
		}
	}
	if s.Settings.TimeZone == "" {
		s.Settings.TimeZone = "UTC"
	}

	socials, err := q.ListSocials(ctx)
	if err != nil {
		return nil, wrap("socials", err)
	}
	for _, r := range socials {
		s.Socials = append(s.Socials, Social{Label: r.Label, Href: LinksURL(r.Slug)})
	}

	now, err := q.ListNowLines(ctx)
	if err != nil {
		return nil, wrap("now", err)
	}
	for _, r := range now {
		s.Now = append(s.Now, NowLine{Text: r.Text, Link: optLink(r.LinkLabel, r.LinkHref)})
	}

	work, err := q.ListWork(ctx)
	if err != nil {
		return nil, wrap("work", err)
	}
	for _, r := range work {
		w := Work{
			From: r.FromDate, To: r.ToDate, Title: r.Title, Company: r.Company,
			Link: r.Link, Bullets: Lines(r.Bullets), Tech: Lines(r.Tech),
		}
		if u, err := url.Parse(r.Link); err == nil && u.Host != "" {
			w.LinkHost = strings.TrimPrefix(u.Hostname(), "www.")
		}
		s.Work = append(s.Work, w)
	}

	projects, err := q.ListProjects(ctx)
	if err != nil {
		return nil, wrap("projects", err)
	}
	for _, r := range projects {
		s.Projects = append(s.Projects, Project{
			Title: r.Title, Subtitle: r.Subtitle, Description: r.Description, Tone: r.Tone,
			Link: r.Link, GitHub: r.Github, Images: Lines(r.Images), Tech: Lines(r.Technologies),
		})
	}

	groups, err := q.ListTechGroups(ctx)
	if err != nil {
		return nil, wrap("tech groups", err)
	}
	for _, r := range groups {
		if r.Visible == 0 {
			continue
		}
		g := TechGroup{Title: r.Title, Blurb: r.Blurb, Items: Lines(r.Items)}
		s.TechGroups = append(s.TechGroups, g)
		for _, it := range g.Items {
			if len(s.MarqueeItems) < 40 {
				s.MarqueeItems = append(s.MarqueeItems, it)
			}
		}
	}

	greetings, err := q.ListGreetings(ctx)
	if err != nil {
		return nil, wrap("greetings", err)
	}
	for _, r := range greetings {
		s.Greetings = append(s.Greetings, r.Text)
	}
	gj, _ := json.Marshal(s.Greetings)
	s.GreetingsJSON = string(gj)

	hobbies, err := q.ListHobbies(ctx)
	if err != nil {
		return nil, wrap("hobbies", err)
	}
	for _, r := range hobbies {
		s.Hobbies = append(s.Hobbies, Hobby{Title: r.Title, Body: r.Body, Tone: r.Tone, Link: optLink(r.LinkLabel, r.LinkHref)})
	}

	langs, err := q.ListLanguages(ctx)
	if err != nil {
		return nil, wrap("languages", err)
	}
	for _, r := range langs {
		pct := int(r.Pct)
		s.Languages = append(s.Languages, Language{Name: r.Name, Level: r.Level, Pct: pct, Filled: (pct*20 + 50) / 100})
	}

	setup, err := q.ListSetup(ctx)
	if err != nil {
		return nil, wrap("setup", err)
	}
	for _, r := range setup {
		s.Setup = append(s.Setup, KV{Key: r.Key, Value: r.Value})
	}

	routine, err := q.ListRoutine(ctx)
	if err != nil {
		return nil, wrap("routine", err)
	}
	for _, r := range routine {
		s.Routine = append(s.Routine, Routine{Time: r.Time, What: r.What})
	}

	plans, err := q.ListPlans(ctx)
	if err != nil {
		return nil, wrap("plans", err)
	}
	for _, r := range plans {
		s.Plans = append(s.Plans, Plan{What: r.What, Status: r.Status})
	}

	counters, err := q.ListCounters(ctx)
	if err != nil {
		return nil, wrap("counters", err)
	}
	for _, r := range counters {
		s.Counters = append(s.Counters, Counter{Value: r.Value, Label: r.Label, Raw: r.Raw != 0, Suffix: r.Suffix})
	}

	notes, err := q.ListGuestbook(ctx)
	if err != nil {
		return nil, wrap("guestbook", err)
	}
	for _, r := range notes {
		date := r.CreatedAt
		if len(date) >= 10 {
			date = date[:10]
		}
		s.Notes = append(s.Notes, Note{
			ID: r.ID, Name: r.Name, Message: r.Message, Tone: r.Tone, Date: date,
			Hearts: r.Hearts, OwnerHearted: r.OwnerHearted != 0,
		})
	}

	if s.QuoteCount, err = q.CountQuotes(ctx); err != nil {
		return nil, wrap("quotes", err)
	}

	return s, nil
}

// Store holds the current snapshot and notifies listeners when it changes.
type Store struct {
	q   *db.Queries
	cur atomic.Pointer[Snapshot]

	mu        sync.Mutex // serializes reloads
	listeners []func(*Snapshot)
}

func NewStore(ctx context.Context, q *db.Queries) (*Store, error) {
	st := &Store{q: q}
	snap, err := Load(ctx, q)
	if err != nil {
		return nil, err
	}
	st.cur.Store(snap)
	return st, nil
}

func (st *Store) Get() *Snapshot { return st.cur.Load() }

// OnChange registers fn to run (synchronously) after every reload.
func (st *Store) OnChange(fn func(*Snapshot)) {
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
	st.cur.Store(snap)
	for _, fn := range st.listeners {
		fn(snap)
	}
	return nil
}
