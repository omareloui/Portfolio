package server

import (
	"context"
	"log/slog"
	"net/http"
	netmail "net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/omareloui/portfolio/internal/i18n"
	"github.com/omareloui/portfolio/internal/mail"
	"github.com/omareloui/portfolio/internal/view"
)

const (
	contactsPerHour    = 3  // per visitor IP
	contactsPerHourAll = 20 // for the whole site
	maxLinksPerContact = 3
)

// contactRedirect sends the visitor back to the contact card with the
// result in the query (the home page is cached, a script shows it).
func (s *Server) contactRedirect(w http.ResponseWriter, r *http.Request, lang i18n.Lang, key string, kv ...string) {
	q := "?contact=sent"
	if key != "" {
		q = "?contact_error=" + url.QueryEscape(s.store.Get(lang).Tf(key, kv...))
	}
	http.Redirect(w, r, lang.Href("/")+q+"#contact", http.StatusSeeOther)
}

// handleContactToken stamps when the contact form was loaded.
func (s *Server) handleContactToken(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, map[string]string{"t": s.signToken(time.Now())})
}

// handleContact emails a contact form message to the site owner, with the
// visitor's address as Reply-To. Sent synchronously so a failure is shown.
func (s *Server) handleContact(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		s.contactRedirect(w, r, i18n.EN, "contact.err_form")
		return
	}
	lang := s.lang(i18n.Parse(r.PostForm.Get("lang")))

	// Honeypot: humans never see this field. Pretend it worked.
	if r.PostForm.Get("website") != "" {
		s.contactRedirect(w, r, lang, "")
		return
	}

	name := cleanText(r.PostForm.Get("name"), true)
	email := strings.TrimSpace(r.PostForm.Get("email"))
	msg := cleanText(r.PostForm.Get("message"), false)
	addr, addrErr := netmail.ParseAddress(email)
	switch {
	case name == "" || email == "" || msg == "":
		s.contactRedirect(w, r, lang, "contact.err_missing")
		return
	case utf8.RuneCountInString(name) > view.MaxContactName:
		s.contactRedirect(w, r, lang, "gb.err_name")
		return
	case addrErr != nil || addr.Address != email || len(email) > view.MaxContactEmail:
		s.contactRedirect(w, r, lang, "contact.err_email")
		return
	case utf8.RuneCountInString(msg) > view.MaxContactMessage:
		s.contactRedirect(w, r, lang, "gb.err_message", "n", strconv.Itoa(view.MaxContactMessage))
		return
	case strings.Count(strings.ToLower(msg), "http") > maxLinksPerContact || strings.Contains(strings.ToLower(name), "http"):
		s.contactRedirect(w, r, lang, "gb.err_links")
		return
	}

	// The page is cached, so its load time comes from a signed token the
	// page's JS fetches (handleContactToken) and drops into the form. Same
	// rules as the guestbook: no token is an error, a form filled faster than
	// a person could is silently dropped.
	if !s.sessions.IsAdmin(r) {
		age, ok := s.signTokenAge(r.PostForm.Get("t"))
		switch {
		case !ok || age > maxSignAge:
			s.contactRedirect(w, r, lang, "gb.err_token")
			return
		case age < minSignDelay:
			s.contactRedirect(w, r, lang, "")
			return
		}
	}

	if !s.sessions.IsAdmin(r) && !s.contactLimit.allow(rateKey(s.clientIP(r))) {
		s.contactRedirect(w, r, lang, "contact.err_rate")
		return
	}
	to := s.store.Get(i18n.EN).Settings.MailTo()
	if s.cfg.Mail == nil || to == "" || !s.contactCap.allow("") {
		if s.cfg.Mail != nil && to != "" {
			slog.Warn("contact form: site-wide hourly cap reached")
		}
		s.contactRedirect(w, r, lang, "contact.err_send")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	err := s.cfg.Mail.Send(ctx, mail.Msg{
		To:      to,
		ReplyTo: email,
		Subject: "Portfolio contact: " + name,
		Text: name + " <" + email + "> wrote through the contact form (" + string(lang) + "):\n\n" +
			msg + "\n\n— Reply to this email to answer them.\n",
	})
	if err != nil {
		slog.Error("contact form send", "err", err)
		s.contactRedirect(w, r, lang, "contact.err_send")
		return
	}
	s.contactRedirect(w, r, lang, "")
}

// adminAlert is the admin's Notify hook: alerts go out only while enabled.
func (s *Server) adminAlert(subject, text string) {
	if s.store.Get(i18n.EN).Settings.NotifyAdmin {
		s.notifier.Notify("Portfolio admin: "+subject, text)
	}
}
