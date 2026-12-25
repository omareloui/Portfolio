package admin

import (
	"bytes"
	"net/http"
	"net/url"
	"strings"

	"github.com/omareloui/portfolio/internal/i18n"
	"github.com/omareloui/portfolio/internal/view"
)

// SocialView is the social preview page: how a link to one public page looks
// when shared, and the text and image behind it.
type SocialView struct {
	Pages  []view.SEOPage
	Page   view.SEOPage
	Lang   i18n.Lang // the language previewed
	Fields []Field   // this page's title and description
	Shared []Field   // the same on every page
	Vals   map[string]string
	OG     view.OG
	Image  string // the saved image as the admin can load it
	Tags   string // the saved tags, as served
}

// socialShared are the preview fields every page shares. Keys with a dot
// are site text (ui_text); the rest are settings.
var socialShared = []Field{
	{Col: "site.og_site_name", Label: "Site name", Kind: Text, I18n: true, Hint: "Shown above the title on Facebook, Telegram, Discord…"},
	{Col: "site.og_image_alt", Label: "Image description", Kind: Text, I18n: true, Hint: "Alt text of the image, read by screen readers."},
	{Col: "og_image", Label: "Image", Kind: Image, Upload: "og", Opt: true, Hint: "PNG or JPG, 1200×630. Some sites skip WebP and AVIF. Empty uses " + view.DefaultOGImage + "."},
}

func socialFields(sp view.SEOPage) []Field {
	return []Field{
		{Col: sp.TitleKey, Label: "Title", Kind: Text, I18n: true, Hint: "Keep it under about 60 characters or it gets cut."},
		{Col: sp.DescKey, Label: "Description", Kind: Textarea, I18n: true, Hint: "Also the search snippet. About 150 characters show in full."},
	}
}

// socialPage picks the page from ?page=, Home by default.
func socialPage(r *http.Request) view.SEOPage {
	return view.SEOPageFor(r.URL.Query().Get("page"))
}

func socialURL(sp view.SEOPage, l i18n.Lang) string {
	q := url.Values{"page": {sp.Path}}
	if l != i18n.EN {
		q.Set("lang", string(l))
	}
	return "/admin/social?" + q.Encode()
}

func (a *Admin) socialPage(w http.ResponseWriter, r *http.Request) {
	sp := socialPage(r)
	l := i18n.Parse(r.URL.Query().Get("lang"))
	fields := socialFields(sp)
	all := append(append([]Field{}, fields...), socialShared...)
	vals, err := a.socialVals(r, all)
	if err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	snap := a.cfg.Store.Get(l)
	p := view.Page{Lang: l, Path: sp.Path}
	og := view.OGFor(p, snap)
	var tags bytes.Buffer
	if err := view.OGTags(og, snap.Settings.Langs, l).Render(r.Context(), &tags); err != nil {
		a.cfg.OnError(w, r, err)
		return
	}
	v := SocialView{
		Pages: view.SEOPages, Page: sp, Lang: l,
		Fields: fields, Shared: socialShared, Vals: vals,
		OG: og, Image: vals["og_image"], Tags: strings.ReplaceAll(tags.String(), "><", ">\n<"),
	}
	if v.Image == "" {
		v.Image = view.DefaultOGImage
	}
	msg, kind := flash(r)
	a.page(w, r, http.StatusOK, "Social preview", func() error {
		return Social(a.chrome("Social preview"), v, msg, kind).Render(a.withLibrary(r, socialShared), w)
	})
}

// socialVals reads the current value of each field, translations included.
func (a *Admin) socialVals(r *http.Request, fields []Field) (map[string]string, error) {
	vals := map[string]string{}
	settings, err := a.settingVals(r.Context())
	if err != nil {
		return nil, err
	}
	for _, f := range fields {
		if !isUIKey(f.Col) {
			vals[f.Col] = settings[f.Col]
			continue
		}
		var en, es, ar string
		err := a.cfg.DB.R.QueryRowContext(r.Context(),
			`SELECT value, value_es, value_ar FROM ui_text WHERE key = ?`, f.Col).Scan(&en, &es, &ar)
		if err != nil {
			// Not stored yet: show the built-in copy.
			d := i18n.Defaults[f.Col]
			en, es, ar = d.EN, d.ES, d.AR
		}
		vals[f.Col], vals[i18n.ES.Col(f.Col)], vals[i18n.AR.Col(f.Col)] = en, es, ar
	}
	return vals, nil
}

func isUIKey(col string) bool {
	_, ok := i18n.Defaults[col]
	return ok
}

func (a *Admin) socialPost(w http.ResponseWriter, r *http.Request) {
	sp := socialPage(r)
	back := socialURL(sp, i18n.Parse(r.URL.Query().Get("lang")))
	fields := append(socialFields(sp), socialShared...)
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
		table := "settings"
		if isUIKey(f.Col) {
			table = "ui_text"
		}
		es, ar := vals[i18n.ES.Col(f.Col)], vals[i18n.AR.Col(f.Col)]
		if !f.I18n {
			es, ar = "", ""
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO `+table+` (key, value, value_es, value_ar) VALUES (?, ?, ?, ?)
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
