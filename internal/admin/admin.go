// Package admin is a minimal, no-JS content editor for every table, behind a
// single password. Forms post back to the same URL; each successful write
// reloads the content snapshot, which re-renders the cached public pages.
package admin

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/omareloui/portfolio/internal/auth"
	"github.com/omareloui/portfolio/internal/content"
	"github.com/omareloui/portfolio/internal/db"
	"github.com/omareloui/portfolio/internal/i18n"
	"github.com/omareloui/portfolio/internal/uploads"
)

type Config struct {
	DB           *db.DB
	Store        *content.Store
	Sessions     *auth.Sessions
	PasswordHash string
	CSS, JS      string
	ClientIP     func(*http.Request) string
	OnError      func(http.ResponseWriter, *http.Request, error)
	Resume       ResumeCache    // optional
	Uploads      *uploads.Store // optional; image fields take paths only without it
	// Notify emails the owner an alert (optional): logins, lockouts, restores.
	Notify func(subject, text string)
}

// ResumeCache is the server's in-memory copy of the resume PDF.
type ResumeCache interface {
	Status() string
	Refresh(ctx context.Context) error
}

type Admin struct {
	cfg   Config
	mux   *http.ServeMux
	login *loginLimiter
}

func New(cfg Config) *Admin {
	a := &Admin{cfg: cfg, mux: http.NewServeMux(), login: newLoginLimiter()}
	m := a.mux
	m.HandleFunc("GET /admin/login", a.loginPage)
	m.HandleFunc("POST /admin/login", a.loginPost)
	m.HandleFunc("POST /admin/logout", a.logout)

	m.HandleFunc("GET /admin", a.authed(a.dashboard))
	m.HandleFunc("GET /admin/{$}", a.authed(a.dashboard))
	m.HandleFunc("GET /admin/analytics", a.authed(a.analyticsPage))
	m.HandleFunc("GET /admin/settings", a.authed(a.settingsPage))
	m.HandleFunc("POST /admin/settings", a.authed(a.settingsPost))
	m.HandleFunc("POST /admin/settings/resume", a.authed(a.refreshResume))
	m.HandleFunc("GET /admin/visibility", a.authed(a.visibilityPage))
	m.HandleFunc("POST /admin/visibility", a.authed(a.visibilityPost))
	m.HandleFunc("GET /admin/social", a.authed(a.socialPage))
	m.HandleFunc("POST /admin/social", a.authed(a.socialPost))
	m.HandleFunc("GET /admin/backup", a.authed(a.backupPage))
	m.HandleFunc("GET /admin/backup/download", a.authed(a.downloadBackup))
	m.HandleFunc("POST /admin/backup/import", a.authed(a.importBackup))
	m.HandleFunc("POST /admin/backup/saved", a.authed(a.saveCopy))
	m.HandleFunc("GET /admin/backup/saved/{name}", a.authed(a.downloadSaved))
	m.HandleFunc("POST /admin/backup/saved/{name}/restore", a.authed(a.restoreSaved))
	m.HandleFunc("POST /admin/backup/saved/{name}/delete", a.authed(a.removeSaved))
	m.HandleFunc("GET /admin/{res}", a.authed(a.list))
	m.HandleFunc("POST /admin/{res}/order", a.authed(a.reorder))
	m.HandleFunc("POST /admin/{res}/{id}/toggle", a.authed(a.toggle))
	m.HandleFunc("GET /admin/{res}/new", a.authed(a.editPage))
	m.HandleFunc("POST /admin/{res}/new", a.authed(a.save))
	m.HandleFunc("GET /admin/{res}/{id}", a.authed(a.editPage))
	m.HandleFunc("POST /admin/{res}/{id}", a.authed(a.save))
	m.HandleFunc("POST /admin/{res}/{id}/delete", a.authed(a.remove))
	return a
}

func (a *Admin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	a.mux.ServeHTTP(w, r)
}

func (a *Admin) authed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.cfg.Sessions.IsAdmin(r) {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func (a *Admin) page(w http.ResponseWriter, r *http.Request, status int, title string, body func() error) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := body(); err != nil {
		slog.Error("admin render", "title", title, "err", err)
	}
}

func flash(r *http.Request) (msg, kind string) {
	q := r.URL.Query()
	if v := q.Get("ok"); v != "" {
		return v, "ok"
	}
	if v := q.Get("err"); v != "" {
		return v, "error"
	}
	return "", ""
}

func redirectFlash(w http.ResponseWriter, r *http.Request, to, key, msg string) {
	to, frag, _ := strings.Cut(to, "#")
	if frag != "" {
		frag = "#" + frag
	}
	http.Redirect(w, r, to+"?"+key+"="+url.QueryEscape(msg)+frag, http.StatusSeeOther)
}

// ---- auth ----------------------------------------------------------------

func (a *Admin) loginPage(w http.ResponseWriter, r *http.Request) {
	if a.cfg.Sessions.IsAdmin(r) {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	msg, kind := flash(r)
	a.page(w, r, http.StatusOK, "login", func() error {
		return LoginPage(a.chrome("Log in"), msg, kind).Render(r.Context(), w)
	})
}

func (a *Admin) loginPost(w http.ResponseWriter, r *http.Request) {
	ip := a.cfg.ClientIP(r)
	if ok, first := a.login.allow(ip); !ok {
		if first {
			a.notify("login locked out", fmt.Sprintf("%d wrong passwords from %s; further attempts from it are refused for %s.\n\n%s", loginAttempts, ip, loginWindow, requestInfo(r)))
		}
		redirectFlash(w, r, "/admin/login", "err", "Too many attempts. Wait a few minutes.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := r.ParseForm(); err != nil || !auth.CheckPassword(a.cfg.PasswordHash, r.PostForm.Get("password")) {
		// argon2 already makes each guess slow; this just evens out timing further.
		time.Sleep(300 * time.Millisecond)
		redirectFlash(w, r, "/admin/login", "err", "Wrong password.")
		return
	}
	a.login.reset(ip)
	a.cfg.Sessions.Login(w)
	a.notify("new login", "Someone logged in to /admin from "+ip+". If it wasn't you, change the admin password and SESSION_KEY.\n\n"+requestInfo(r))
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// notify sends an alert through cfg.Notify, when set.
func (a *Admin) notify(subject, text string) {
	if a.cfg.Notify != nil {
		a.cfg.Notify(subject, text)
	}
}

// requestInfo describes who sent r, for alerts.
func requestInfo(r *http.Request) string {
	return "Time: " + time.Now().UTC().Format(time.RFC1123) + "\nUser agent: " + r.UserAgent() + "\n"
}

func (a *Admin) logout(w http.ResponseWriter, r *http.Request) {
	a.cfg.Sessions.Logout(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ---- pages -----------------------------------------------------------------

func (a *Admin) dashboard(w http.ResponseWriter, r *http.Request) {
	counts := make(map[string]int64, len(Resources))
	for _, res := range Resources {
		var n int64
		if err := a.cfg.DB.R.QueryRowContext(r.Context(), "SELECT count(*) FROM "+res.Table).Scan(&n); err != nil {
			a.cfg.OnError(w, r, err)
			return
		}
		counts[res.Slug] = n
	}
	snap, err := a.snapshot(r)
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	msg, kind := flash(r)
	a.page(w, r, http.StatusOK, "dashboard", func() error {
		return Dashboard(a.chrome("Admin"), counts, &snap, msg, kind).Render(r.Context(), w)
	})
}

func (a *Admin) backupPage(w http.ResponseWriter, r *http.Request) {
	saved, err := a.cfg.DB.ListSaved()
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	msg, kind := flash(r)
	a.page(w, r, http.StatusOK, "backup", func() error {
		return Backup(a.chrome("Backup"), saved, a.cfg.DB.Path != "", msg, kind).Render(r.Context(), w)
	})
}

func (a *Admin) resource(w http.ResponseWriter, r *http.Request) *Resource {
	res, ok := bySlug[r.PathValue("res")]
	if !ok {
		http.NotFound(w, r)
		return nil
	}
	return res
}

// Row is one record as display strings, keyed by column. ID is its primary
// key ("" for a new row).
type Row struct {
	ID   string
	Vals map[string]string
}

// pkArg validates a primary key taken from the URL.
func (r *Resource) pkArg(id string) (any, bool) {
	if r.pk() != "id" {
		return id, id != ""
	}
	n, err := strconv.ParseInt(id, 10, 64)
	return n, err == nil
}

func (a *Admin) list(w http.ResponseWriter, r *http.Request) {
	res := a.resource(w, r)
	if res == nil {
		return
	}
	cols := append([]string(nil), res.List...)
	for _, f := range res.Fields { // translations, for the "missing" marker
		if f.I18n {
			for _, c := range f.cols() {
				if !slices.Contains(cols, c) {
					cols = append(cols, c)
				}
			}
		}
	}
	order := res.OrderBy
	if order == "" {
		order = "pos, id"
	}
	q := "SELECT " + res.pk() + ", " + strings.Join(cols, ", ") + " FROM " + res.Table + " ORDER BY " + order + " LIMIT 1000"
	rows, err := a.queryRows(r.Context(), q, len(cols), cols)
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	msg, kind := flash(r)
	a.page(w, r, http.StatusOK, res.Title, func() error {
		return List(a.chrome(res.Title), res, rows, msg, kind).Render(r.Context(), w)
	})
}

func (a *Admin) queryRows(ctx context.Context, q string, n int, cols []string, args ...any) ([]Row, error) {
	rows, err := a.cfg.DB.R.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		vals := make([]any, n+1)
		ptrs := make([]any, n+1)
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := Row{ID: toString(vals[0]), Vals: make(map[string]string, n)}
		for i, c := range cols {
			row.Vals[c] = toString(vals[i+1])
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func toString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case []byte:
		return string(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		return fmt.Sprint(t)
	}
}

func (r *Resource) cols() []string {
	cols := make([]string, 0, len(r.Fields)+1)
	if r.Ordered {
		cols = append(cols, "pos")
	}
	for _, f := range r.Fields {
		cols = append(cols, f.cols()...)
	}
	return cols
}

func (a *Admin) editPage(w http.ResponseWriter, r *http.Request) {
	res := a.resource(w, r)
	if res == nil {
		return
	}
	row, ok := a.loadRow(w, r, res)
	if !ok {
		return
	}
	msg, kind := flash(r)
	title := "New " + strings.ToLower(res.Title)
	if row.ID != "" {
		title = "Edit " + strings.ToLower(res.Title)
	}
	a.page(w, r, http.StatusOK, title, func() error {
		return Edit(a.chrome(title), res, row, msg, kind).Render(a.withLibrary(r, res.Fields), w)
	})
}

// loadRow returns the existing row for /{res}/{id}, or defaults for /new.
func (a *Admin) loadRow(w http.ResponseWriter, r *http.Request, res *Resource) (Row, bool) {
	idStr := r.PathValue("id")
	if idStr == "" {
		if res.NoCreate {
			http.NotFound(w, r)
			return Row{}, false
		}
		row := Row{Vals: map[string]string{}}
		if res.Ordered {
			var next int64
			_ = a.cfg.DB.R.QueryRowContext(r.Context(), "SELECT coalesce(max(pos), 0) + 1 FROM "+res.Table).Scan(&next)
			row.Vals["pos"] = strconv.FormatInt(next, 10)
		}
		for _, f := range res.Fields {
			switch f.Kind {
			case Color:
				row.Vals[f.Col] = "#e8643c"
			case Bool:
				if f.Col == "visible" {
					row.Vals[f.Col] = "1"
				}
			case Select:
				row.Vals[f.Col] = f.Options[len(f.Options)-1]
			}
		}
		return row, true
	}
	id, ok := res.pkArg(idStr)
	if !ok {
		http.NotFound(w, r)
		return Row{}, false
	}
	cols := res.cols()
	rows, err := a.queryRows(r.Context(), "SELECT "+res.pk()+", "+strings.Join(cols, ", ")+" FROM "+res.Table+" WHERE "+res.pk()+" = ?", len(cols), cols, id)
	if err != nil {
		a.cfg.OnError(w, r, err)
		return Row{}, false
	}
	if len(rows) == 0 {
		http.NotFound(w, r)
		return Row{}, false
	}
	return rows[0], true
}

// dbTimeLayout matches the schema's strftime('%Y-%m-%dT%H:%M:%SZ') default,
// so string comparisons on created_at keep working.
const dbTimeLayout = "2006-01-02T15:04:05Z"

func parseDateTime(v string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, nil
	}
	return time.Parse(time.DateOnly, v)
}

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)

// parseForm validates the posted fields into SQL args, in res.cols() order.
func parseForm(res *Resource, form url.Values) ([]any, error) {
	args := make([]any, 0, len(res.Fields)+1)
	if res.Ordered {
		pos, err := strconv.ParseInt(strings.TrimSpace(form.Get("pos")), 10, 64)
		if err != nil {
			return nil, errors.New("Order must be a number.")
		}
		args = append(args, pos)
	}
	for _, f := range res.Fields {
		for i, col := range f.cols() {
			g := f
			if i > 0 { // a translation: optional, labelled with its language
				g.Opt = true
				g.Label = f.Label + " (" + strings.TrimPrefix(col[len(f.Col):], "_") + ")"
			}
			v, err := parseValue(g, form.Get(col))
			if err != nil {
				return nil, err
			}
			args = append(args, v)
		}
	}
	return args, nil
}

// parseValue validates one posted value for f.
func parseValue(f Field, raw string) (any, error) {
	v := strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
	switch f.Kind {
	case Int:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%s must be a whole number.", f.Label)
		}
		if f.Col == "pct" && (n < 0 || n > 100) {
			return nil, errors.New("Percent must be between 0 and 100.")
		}
		return n, nil
	case Bool:
		if v == "1" || v == "on" {
			return int64(1), nil
		}
		return int64(0), nil
	case Select:
		if !slices.Contains(f.Options, v) {
			return nil, fmt.Errorf("Pick a valid %s.", strings.ToLower(f.Label))
		}
	case Color:
		if !colorRe.MatchString(v) {
			return nil, fmt.Errorf("%s must be a hex color like #e8643c.", f.Label)
		}
	case URL, Image:
		if v != "" {
			u, err := url.Parse(v)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http" && u.Scheme != "mailto" && !strings.HasPrefix(v, "/")) {
				return nil, fmt.Errorf("%s must be an http(s) URL or a /path.", f.Label)
			}
		}
	case Lines, Images:
		v = strings.Join(content.Lines(v), "\n")
	case Month:
		if _, _, ok := i18n.ParseMonth(v); v != "" && !ok {
			return nil, fmt.Errorf("%s must be a month like 2026-10.", f.Label)
		}
	case DateTime:
		if v != "" {
			t, err := parseDateTime(v)
			if err != nil {
				return nil, fmt.Errorf("%s must be a date like 2026-12-18 or 2026-12-18T10:00:00Z.", f.Label)
			}
			v = t.UTC().Format(dbTimeLayout)
		}
	}
	if v == "" && !f.Opt {
		return nil, fmt.Errorf("%s is required.", f.Label)
	}
	return v, nil
}

// argMap pairs parseForm's args with their columns.
func argMap(res *Resource, args []any) map[string]any {
	cols := res.cols()
	m := make(map[string]any, len(cols))
	for i, c := range cols {
		m[c] = args[i]
	}
	return m
}

func (a *Admin) save(w http.ResponseWriter, r *http.Request) {
	res := a.resource(w, r)
	if res == nil {
		return
	}
	formMsg, err := readForm(w, r, 256<<10)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	// On failure, re-render the form with what was posted so nothing is lost.
	fail := func(msg string) {
		row := Row{ID: r.PathValue("id"), Vals: map[string]string{}}
		for _, c := range res.cols() {
			row.Vals[c] = r.PostForm.Get(c)
		}
		a.page(w, r, http.StatusUnprocessableEntity, res.Title, func() error {
			return Edit(a.chrome(res.Title), res, row, msg, "error").Render(a.withLibrary(r, res.Fields), w)
		})
	}

	if formMsg != "" { // nothing usable was posted: start over from the saved row
		redirectFlash(w, r, r.URL.Path, "err", formMsg)
		return
	}
	args, err := parseForm(res, r.PostForm)
	if err != nil {
		fail(err.Error())
		return
	}
	cols := res.cols()
	// Store uploads only once the rest of the form is valid.
	vals := argMap(res, args)
	undoUploads, err := a.attachUploads(res.Fields, r, vals)
	if err != nil {
		if msg, ok := uploadErr(err); ok {
			fail(msg)
			return
		}
		a.cfg.OnError(w, r, err)
		return
	}
	for i, c := range cols {
		args[i] = vals[c]
	}
	ctx := r.Context()
	idStr := r.PathValue("id")

	if idStr == "" {
		if res.NoCreate {
			http.NotFound(w, r)
			return
		}
		ph := strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")
		_, err = a.cfg.DB.W.ExecContext(ctx,
			"INSERT INTO "+res.Table+" ("+strings.Join(cols, ", ")+") VALUES ("+ph+")", args...)
	} else {
		id, ok := res.pkArg(idStr)
		if !ok {
			http.NotFound(w, r)
			return
		}
		sets := make([]string, len(cols))
		for i, c := range cols {
			sets[i] = c + " = ?"
		}
		var n int64
		var result sql.Result
		result, err = a.cfg.DB.W.ExecContext(ctx, "UPDATE "+res.Table+" SET "+strings.Join(sets, ", ")+" WHERE "+res.pk()+" = ?", append(args, id)...)
		if err == nil {
			n, _ = result.RowsAffected()
			if n == 0 {
				http.NotFound(w, r)
				return
			}
		}
	}
	if err != nil {
		undoUploads()
		if strings.Contains(err.Error(), "constraint") {
			fail("That conflicts with an existing row or breaks a rule: " + err.Error())
			return
		}
		a.cfg.OnError(w, r, err)
		return
	}
	a.reload(ctx)
	redirectFlash(w, r, res.listURL(idStr), "ok", "Saved.")
}

func (a *Admin) remove(w http.ResponseWriter, r *http.Request) {
	res := a.resource(w, r)
	if res == nil {
		return
	}
	id, ok := res.pkArg(r.PathValue("id"))
	if !ok || res.NoDelete {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := r.ParseForm(); err != nil || r.PostForm.Get("confirm") != "yes" {
		redirectFlash(w, r, "/admin/"+res.Slug, "err", "Delete not confirmed.")
		return
	}
	if _, err := a.cfg.DB.W.ExecContext(r.Context(), "DELETE FROM "+res.Table+" WHERE "+res.pk()+" = ?", id); err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	a.reload(r.Context())
	redirectFlash(w, r, "/admin/"+res.Slug, "ok", "Deleted.")
}

// wantsJSON reports whether the request came from the admin script, which
// asks for JSON and updates the page in place instead of following a redirect.
func wantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

// reorder sets pos to 1..n for the posted ids, in the order posted. Rows of a
// scoped resource (see SortScope) must all share the same scope value.
func (a *Admin) reorder(w http.ResponseWriter, r *http.Request) {
	res := a.resource(w, r)
	if res == nil {
		return
	}
	if !res.Ordered {
		http.NotFound(w, r)
		return
	}
	fail := func(status int, msg string) {
		if wantsJSON(r) {
			http.Error(w, msg, status)
			return
		}
		redirectFlash(w, r, "/admin/"+res.Slug, "err", msg)
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	raw := r.PostForm["id"]
	if len(raw) == 0 {
		fail(http.StatusBadRequest, "Nothing to reorder.")
		return
	}
	ids := make([]any, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, s := range raw {
		id, ok := res.pkArg(s)
		if !ok || seen[s] {
			fail(http.StatusBadRequest, "Bad row list.")
			return
		}
		seen[s] = true
		ids = append(ids, id)
	}
	ctx := r.Context()
	tx, err := a.cfg.DB.W.BeginTx(ctx, nil)
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	defer tx.Rollback()
	if res.SortScope != "" {
		ph := strings.TrimSuffix(strings.Repeat("?, ", len(ids)), ", ")
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT count(DISTINCT "+res.SortScope+") FROM "+res.Table+" WHERE "+res.pk()+" IN ("+ph+")", ids...).Scan(&n); err != nil {
			a.cfg.OnError(w, r, err)
			return
		}
		if n > 1 {
			fail(http.StatusBadRequest, "Rows can only be reordered within the same "+res.SortScope+".")
			return
		}
	}
	for i, id := range ids {
		result, err := tx.ExecContext(ctx, "UPDATE "+res.Table+" SET pos = ? WHERE "+res.pk()+" = ?", i+1, id)
		if err != nil {
			a.cfg.OnError(w, r, err)
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			fail(http.StatusNotFound, "A row no longer exists; reload the page.")
			return
		}
	}
	if err := tx.Commit(); err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	a.reload(ctx)
	if wantsJSON(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	redirectFlash(w, r, "/admin/"+res.Slug, "ok", "Order saved.")
}

// toggle flips a row's show/hide flag.
func (a *Admin) toggle(w http.ResponseWriter, r *http.Request) {
	res := a.resource(w, r)
	if res == nil {
		return
	}
	f := res.visibilityField()
	id, ok := res.pkArg(r.PathValue("id"))
	if f == nil || !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	var v int64
	err := a.cfg.DB.W.QueryRowContext(ctx, "UPDATE "+res.Table+" SET "+f.Col+" = 1 - "+f.Col+" WHERE "+res.pk()+" = ? RETURNING "+f.Col, id).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	a.reload(ctx)
	shown := (v == 1) == (f.Col == "visible")
	if wantsJSON(r) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"shown":%t}`, shown)
		return
	}
	msg := "Hidden."
	if shown {
		msg = "Shown."
	}
	redirectFlash(w, r, "/admin/"+res.Slug+"#row-"+r.PathValue("id"), "ok", msg)
}

// settingVals reads every setting into form values, translations included.
func (a *Admin) settingVals(ctx context.Context) (map[string]string, error) {
	vals := map[string]string{}
	rows, err := a.cfg.DB.RQ.ListSettings(ctx)
	if err != nil {
		return nil, err
	}
	for _, kv := range rows {
		vals[kv.Key] = kv.Value
		vals[i18n.ES.Col(kv.Key)] = kv.ValueEs
		vals[i18n.AR.Col(kv.Key)] = kv.ValueAr
	}
	return vals, nil
}

func (a *Admin) settingsPage(w http.ResponseWriter, r *http.Request) {
	vals, err := a.settingVals(r.Context())
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	resume := ""
	if a.cfg.Resume != nil {
		resume = a.cfg.Resume.Status()
	}
	msg, kind := flash(r)
	a.page(w, r, http.StatusOK, "Settings", func() error {
		return Settings(a.chrome("Settings"), vals, resume, msg, kind).Render(a.withLibrary(r, SettingKeys), w)
	})
}

func (a *Admin) visibilityPage(w http.ResponseWriter, r *http.Request) {
	vals, err := a.settingVals(r.Context())
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	msg, kind := flash(r)
	a.page(w, r, http.StatusOK, "Visibility", func() error {
		return Visibility(a.chrome("Visibility"), vals, msg, kind).Render(r.Context(), w)
	})
}

func (a *Admin) visibilityPost(w http.ResponseWriter, r *http.Request) {
	a.saveSettings(w, r, VisibilityKeys, "/admin/visibility")
}

// refreshResume re-downloads the resume PDF now instead of waiting for the
// hourly fetch.
func (a *Admin) refreshResume(w http.ResponseWriter, r *http.Request) {
	if a.cfg.Resume == nil {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if err := a.cfg.Resume.Refresh(ctx); err != nil {
		redirectFlash(w, r, "/admin/settings", "err", "Resume fetch failed: "+err.Error())
		return
	}
	redirectFlash(w, r, "/admin/settings", "ok", "Resume refetched.")
}

func (a *Admin) settingsPost(w http.ResponseWriter, r *http.Request) {
	a.saveSettings(w, r, SettingKeys, "/admin/settings")
}

// saveSettings upserts the settings in fields from the posted form and
// redirects back to the page the form is on.
func (a *Admin) saveSettings(w http.ResponseWriter, r *http.Request, fields []Field, back string) {
	formMsg, err := readForm(w, r, 64<<10)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	if formMsg != "" {
		redirectFlash(w, r, back, "err", formMsg)
		return
	}
	fake := &Resource{Fields: fields}
	args, err := parseForm(fake, r.PostForm)
	if err != nil {
		redirectFlash(w, r, back, "err", err.Error())
		return
	}
	vals := argMap(fake, args)
	if tz, _ := vals["time_zone"].(string); tz != "" {
		if _, err := time.LoadLocation(tz); err != nil {
			redirectFlash(w, r, back, "err", "Unknown time zone: "+tz)
			return
		}
	}
	undoUploads, err := a.attachUploads(fields, r, vals)
	if err != nil {
		if msg, ok := uploadErr(err); ok {
			redirectFlash(w, r, back, "err", msg)
			return
		}
		a.cfg.OnError(w, r, err)
		return
	}
	saved := false
	defer func() {
		if !saved {
			undoUploads()
		}
	}()
	ctx := r.Context()
	tx, err := a.cfg.DB.W.BeginTx(ctx, nil)
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	defer tx.Rollback()
	for _, f := range fields {
		// Settings without translations keep empty value_es / value_ar.
		es, ar := vals[i18n.ES.Col(f.Col)], vals[i18n.AR.Col(f.Col)]
		if !f.I18n {
			es, ar = "", ""
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO settings (key, value, value_es, value_ar) VALUES (?, ?, ?, ?)
			ON CONFLICT (key) DO UPDATE SET value = excluded.value, value_es = excluded.value_es, value_ar = excluded.value_ar`,
			f.Col, vals[f.Col], es, ar); err != nil {
			a.cfg.OnError(w, r, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	saved = true
	a.reload(ctx)
	redirectFlash(w, r, back, "ok", "Saved.")
}

func (a *Admin) reload(ctx context.Context) {
	if err := a.cfg.Store.Reload(ctx); err != nil {
		slog.Error("reload after admin write", "err", err)
	}
}

func (a *Admin) chrome(title string) Chrome {
	return Chrome{Title: title + " | Admin", CSS: a.cfg.CSS, JS: a.cfg.JS}
}
