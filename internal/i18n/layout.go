package i18n

// Section is a group of site-copy keys shown together in the admin, in the
// order they appear on the page.
type Section struct {
	Name string
	Keys []string
}

// Page groups the sections of one page of the site (or of the chrome shared
// by every page).
type Page struct {
	Name     string
	Sections []Section
}

// Layout places every key of Defaults on a page and section, so the admin can
// list site text the way it reads on the site. TestLayout checks that each
// key appears exactly once.
var Layout = []Page{
	{Name: "Every page", Sections: []Section{
		{Name: "Site", Keys: []string{"site.name", "site.og_site_name", "site.og_image_alt"}},
		{Name: "Navigation", Keys: []string{
			"nav.skip", "nav.aria", "nav.home_aria",
			"nav.pro", "nav.pro_short", "nav.personal", "nav.personal_short",
			"nav.guestbook", "nav.resume", "nav.lang_aria", "nav.scroll_top",
		}},
		{Name: "Footer", Keys: []string{"footer.aria", "footer.source", "footer.privacy"}},
		{Name: "Cookie banner", Keys: []string{"consent.aria", "consent.text", "consent.accept", "consent.decline"}},
		{Name: "Screenshot gallery", Keys: []string{"gallery.prev", "gallery.next", "gallery.close", "gallery.img_alt", "photo.soon"}},
		{Name: "Accent picker card", Keys: []string{
			"label.paint", "picker.note", "picker.aria",
			"accent.ember", "accent.leather", "accent.nile", "accent.sand", "accent.brick",
		}},
	}},
	{Name: "Home", Sections: []Section{
		{Name: "SEO", Keys: []string{"site.title", "site.description"}},
		{Name: "Hello", Keys: []string{"label.hello", "home.tag", "home.bio", "home.cta"}},
		{Name: "Me", Keys: []string{"label.me", "home.photo_alt"}},
		{Name: "Now", Keys: []string{"label.now", "now.updated"}},
		{Name: "Local time", Keys: []string{"label.time", "clock.in", "clock.you", "clock.same", "clock.ahead", "clock.behind", "clock.hours"}},
		{Name: "Resume", Keys: []string{"label.resume", "resume.big", "resume.muted", "resume.download", "resume.download_size"}},
		{Name: "Experience", Keys: []string{"label.experience", "work.heading", "work.aria", "work.present", "work.current", "work.fresh", "work.tech_aria"}},
		{Name: "Side projects", Keys: []string{"label.projects", "project.shots", "project.live", "project.source"}},
		{Name: "Stack", Keys: []string{"label.stack", "stack.heading", "stack.aria"}},
		{Name: "Contact", Keys: []string{
			"label.contact", "contact.aria", "contact.dots", "contact.title", "contact.lead",
			"contact.copy", "contact.copied", "contact.failed",
			"contact.form_toggle", "contact.name", "contact.email", "contact.message", "contact.message_ph", "contact.send", "contact.sent",
			"contact.err_form", "contact.err_missing", "contact.err_email", "contact.err_rate", "contact.err_send",
		}},
		{Name: "Off the clock", Keys: []string{"label.offclock", "offclock.title", "offclock.body"}},
		{Name: "Guestbook card", Keys: []string{"label.guestbook", "gbcard.title", "gbcard.body"}},
	}},
	{Name: "Personal", Sections: []Section{
		{Name: "SEO", Keys: []string{"personal.title", "personal.description"}},
		{Name: "Intro", Keys: []string{"label.personal", "personal.kicker", "personal.heading", "personal.lead"}},
		{Name: "Hobbies", Keys: []string{"hobby.shots"}},
		{Name: "Setup", Keys: []string{"label.setup"}},
		{Name: "Languages", Keys: []string{"label.languages"}},
		{Name: "Tinkering", Keys: []string{
			"label.tinker", "tinker.title", "tinker.body", "tinker.link", "tinker.shots",
			"keymap.name", "keymap.aria", "keymap.hrm", "keymap.magic", "keymap.repeat",
		}},
		{Name: "Daily routine", Keys: []string{"label.routine"}},
		{Name: "Plans", Keys: []string{"label.plans", "plans.heading", "plan.done", "plan.ongoing", "plan.planned"}},
		{Name: "Shelf", Keys: []string{"label.shelf", "shelf.heading", "shelf.aria", "shelf.movie", "shelf.game", "shelf.book", "shelf.empty"}},
		{Name: "Guestbook card", Keys: []string{"label.guestbook_p", "personal.gb_title", "personal.gb_body"}},
	}},
	{Name: "Guestbook", Sections: []Section{
		{Name: "SEO", Keys: []string{"guestbook.title", "guestbook.description"}},
		{Name: "Intro", Keys: []string{"gb.heading", "gb.lead"}},
		{Name: "Form", Keys: []string{
			"gb.name", "gb.name_ph", "gb.message", "gb.message_ph",
			"gb.honeypot", "gb.submit", "gb.chars_left",
		}},
		{Name: "Form errors", Keys: []string{
			"gb.err_form", "gb.err_missing", "gb.err_name", "gb.err_message", "gb.err_links", "gb.err_no_links", "gb.err_token", "gb.err_rate",
		}},
		{Name: "Notes", Keys: []string{
			"gb.entries_aria", "gb.empty", "gb.signed", "gb.like", "gb.unlike", "gb.owner_title", "gb.owner_name",
		}},
	}},
	{Name: "Privacy", Sections: []Section{
		{Name: "SEO", Keys: []string{"privacy.title", "privacy.description"}},
		{Name: "Page", Keys: []string{
			"pv.heading", "pv.lead", "pv.collect_h", "pv.collect", "pv.cookies_h", "pv.cookies",
			"pv.keep_h", "pv.keep", "pv.optout_h", "pv.optout", "pv.change", "pv.contact", "pv.geo",
		}},
	}},
	{Name: "404", Sections: []Section{
		{Name: "SEO", Keys: []string{"notfound.title"}},
		{Name: "Page", Keys: []string{"nf.label", "nf.heading", "nf.body", "nf.home", "nf.gif_alt", "nf.quote"}},
	}},
}
