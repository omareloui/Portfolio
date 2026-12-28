package server

import (
	"crypto/hmac"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/omareloui/portfolio/internal/analytics"
	"github.com/omareloui/portfolio/internal/db"
	"github.com/omareloui/portfolio/internal/i18n"
	"github.com/omareloui/portfolio/internal/view"
)

const (
	voterCookie  = "gbv"
	signsPerHour = 3
	// A form token younger than this was filled by a bot, not a person.
	minSignDelay = 3 * time.Second
	// Older than this, the tab sat open too long; ask for a reload.
	maxSignAge = 24 * time.Hour
)

// Note colors, picked server-side so visitors can't inject CSS.
var noteTones = []string{"#e8643c", "#d9b56b", "#2fa39a", "#5b8def", "#b07a4a", "#c26bd9", "#e85050", "#4ade80"}

// gbRedirect sends the visitor back to the guestbook in their language with
// the site-copy message for key.
func (s *Server) gbRedirect(w http.ResponseWriter, r *http.Request, lang i18n.Lang, key string, kv ...string) {
	msg := s.store.Get(lang).Tf(key, kv...)
	target := lang.Href("/guestbook") + "?error=" + url.QueryEscape(msg) + "#sign"
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// cleanText trims, collapses runs of blank lines and strips control chars.
func cleanText(s string, oneLine bool) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	var b strings.Builder
	b.Grow(len(s))
	nl := 0
	for _, r := range s {
		switch {
		case r == '\n':
			if oneLine {
				r = ' '
			} else {
				nl++
				if nl > 1 {
					continue
				}
			}
		case unicode.IsControl(r) || r == '​' || r == '‮':
			continue
		default:
			nl = 0
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

func (s *Server) handleSign(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := r.ParseForm(); err != nil {
		s.gbRedirect(w, r, i18n.EN, "gb.err_form")
		return
	}
	lang := s.lang(i18n.Parse(r.PostForm.Get("lang")))
	gbPath := lang.Href("/guestbook")

	// Honeypot: humans never see this field. Pretend it worked.
	if r.PostForm.Get("website") != "" {
		http.Redirect(w, r, gbPath+"?signed=1", http.StatusSeeOther)
		return
	}

	name := cleanText(r.PostForm.Get("name"), true)
	msg := cleanText(r.PostForm.Get("message"), false)
	switch {
	case name == "" || msg == "":
		s.gbRedirect(w, r, lang, "gb.err_missing")
		return
	case utf8.RuneCountInString(name) > view.MaxNameLen:
		s.gbRedirect(w, r, lang, "gb.err_name")
		return
	case utf8.RuneCountInString(msg) > view.MaxMessageLen:
		s.gbRedirect(w, r, lang, "gb.err_message", "n", strconv.Itoa(view.MaxMessageLen))
		return
	case hasLink(name) || hasLink(msg):
		s.gbRedirect(w, r, lang, "gb.err_no_links")
		return
	}

	// The page is cached, so its load time comes from a signed token the
	// page's JS fetches and drops into the form. No token: a bot posting
	// straight to the endpoint (or JS off). Too young: a bot filling the
	// form instantly, so pretend it worked like the honeypot does.
	if !s.sessions.IsAdmin(r) {
		age, ok := s.signTokenAge(r.PostForm.Get("t"))
		switch {
		case !ok || age > maxSignAge:
			s.gbRedirect(w, r, lang, "gb.err_token")
			return
		case age < minSignDelay:
			http.Redirect(w, r, gbPath+"?signed=1", http.StatusSeeOther)
			return
		}
	}

	ctx := r.Context()
	ipHash := s.sessions.MAC(rateKey(s.clientIP(r)))
	since := time.Now().Add(-time.Hour).UTC().Format("2006-01-02T15:04:05Z")
	n, err := s.db.WQ.RecentGuestbookByIP(ctx, db.RecentGuestbookByIPParams{IpHash: ipHash, CreatedAt: since})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if n >= signsPerHour && !s.sessions.IsAdmin(r) {
		s.gbRedirect(w, r, lang, "gb.err_rate")
		return
	}

	tone := noteTones[int(randUint32()%uint32(len(noteTones)))]
	id, err := s.db.WQ.InsertGuestbook(ctx, db.InsertGuestbookParams{Name: name, Message: msg, Tone: tone, IpHash: ipHash})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.track(w, r, analytics.Sign, gbPath, "", "")
	if !s.sessions.IsAdmin(r) && s.store.Get(i18n.EN).Settings.NotifyGuestbook {
		s.notifier.Notify("New guestbook note from "+name,
			name+" wrote:\n\n"+msg+"\n\nhttps://omareloui.com/guestbook#note-"+strconv.FormatInt(id, 10)+
				"\n\nHide or delete it at https://omareloui.com/admin/guestbook/"+strconv.FormatInt(id, 10)+"\n")
	}
	if err := s.store.Reload(ctx); err != nil {
		slog.Error("reload after sign", "err", err)
	}
	http.Redirect(w, r, gbPath+"?signed=1#note-"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// hasLink reports whether s looks like it carries a URL.
func hasLink(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "http") || strings.Contains(s, "://") || strings.Contains(s, "www.")
}

// signToken stamps when the guestbook page was loaded: "<unix ms>.<mac>".
func (s *Server) signToken(at time.Time) string {
	ts := strconv.FormatInt(at.UnixMilli(), 10)
	return ts + "." + s.sessions.MAC("gbt:"+ts)
}

// signTokenAge checks a token from signToken and returns how old it is.
func (s *Server) signTokenAge(tok string) (time.Duration, bool) {
	ts, mac, ok := strings.Cut(tok, ".")
	if !ok || !hmac.Equal([]byte(mac), []byte(s.sessions.MAC("gbt:"+ts))) {
		return 0, false
	}
	ms, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return 0, false
	}
	return time.Since(time.UnixMilli(ms)), true
}

type heartState struct {
	Counts map[string]int64 `json:"counts"`
	Mine   []int64          `json:"mine"`
	Owner  []int64          `json:"owner"`
	Token  string           `json:"t"`
}

// handleHearts returns live counts. The guestbook page itself is cached, so
// the client patches these in.
func (s *Server) handleHearts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := s.db.RQ.ListHeartState(ctx)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	st := heartState{Counts: make(map[string]int64, len(rows)), Mine: []int64{}, Owner: []int64{}, Token: s.signToken(time.Now())}
	for _, row := range rows {
		st.Counts[strconv.FormatInt(row.ID, 10)] = row.Hearts
		if row.OwnerHearted != 0 {
			st.Owner = append(st.Owner, row.ID)
		}
	}
	if s.sessions.IsAdmin(r) {
		st.Mine = st.Owner
	} else if c, err := r.Cookie(voterCookie); err == nil && validVoter(c.Value) {
		if st.Mine, err = s.db.RQ.ListVoterHearts(ctx, c.Value); err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, st)
}

func validVoter(v string) bool {
	if len(v) != 32 {
		return false
	}
	_, err := hex.DecodeString(v)
	return err == nil
}

func (s *Server) voterID(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie(voterCookie); err == nil && validVoter(c.Value) {
		return c.Value
	}
	b := make([]byte, 16)
	rand.Read(b)
	id := hex.EncodeToString(b)
	http.SetCookie(w, &http.Cookie{
		Name: voterCookie, Value: id, Path: "/guestbook",
		MaxAge: 400 * 24 * 3600, HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode,
	})
	return id
}

// handleHeart toggles a heart. Visitors are identified by an anonymous
// cookie; the admin's heart is the special "♥ Omar" badge instead.
func (s *Server) handleHeart(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !s.heartLimit.allow(s.clientIP(r)) {
		http.Error(w, "slow down", http.StatusTooManyRequests)
		return
	}
	ctx := r.Context()

	st, err := s.db.WQ.GetHeartState(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}

	var mine bool
	count, owner := st.Hearts, st.OwnerHearted != 0
	if s.sessions.IsAdmin(r) {
		owner = !owner
		mine = owner
		err = s.db.WQ.SetOwnerHeart(ctx, db.SetOwnerHeartParams{OwnerHearted: boolInt(owner), ID: id})
	} else {
		voter := s.voterID(w, r)
		count, mine, err = s.toggleVoterHeart(r, id, voter)
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.scheduleReload()
	if mine {
		s.track(w, r, analytics.Heart, s.lang(i18n.Parse(r.PostFormValue("lang"))).Href("/guestbook"), "", "")
	}

	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, map[string]any{"id": id, "count": count, "mine": mine, "owner": owner})
		return
	}
	lang := s.lang(i18n.Parse(r.PostFormValue("lang")))
	http.Redirect(w, r, lang.Href("/guestbook")+"#note-"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *Server) toggleVoterHeart(r *http.Request, id int64, voter string) (count int64, mine bool, err error) {
	ctx := r.Context()
	tx, err := s.db.W.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, err
	}
	defer tx.Rollback()
	q := s.db.WQ.WithTx(tx)

	added, err := q.InsertHeart(ctx, db.InsertHeartParams{EntryID: id, Voter: voter})
	if err != nil {
		return 0, false, err
	}
	mine = true
	if added == 0 { // already hearted → un-heart
		if _, err := q.DeleteHeart(ctx, db.DeleteHeartParams{EntryID: id, Voter: voter}); err != nil {
			return 0, false, err
		}
		mine = false
	}
	count, err = q.SyncHearts(ctx, id)
	if err != nil {
		return 0, false, err
	}
	return count, mine, tx.Commit()
}

// scheduleReload coalesces bursts of heart clicks into one snapshot reload,
// at most once every few seconds, so the cached page's counts (used without
// JS) catch up without re-rendering on every click.
func (s *Server) scheduleReload() {
	select {
	case s.reloadCh <- struct{}{}:
	default:
	}
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func randUint32() uint32 {
	var b [4]byte
	rand.Read(b[:])
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}
