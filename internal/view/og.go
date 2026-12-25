package view

import (
	"path"
	"strings"

	"github.com/omareloui/portfolio/internal/content"
)

// SEOPage is a public page with its own title and description in the site
// text. The admin's social preview lists the same pages.
type SEOPage struct {
	Path, Name        string
	TitleKey, DescKey string
	OGType            string // "" means "website"
}

// SEOPages lists every indexable page, in menu order.
var SEOPages = []SEOPage{
	{Path: "/", Name: "Home", TitleKey: "site.title", DescKey: "site.description", OGType: "profile"},
	{Path: "/personal", Name: "Personal", TitleKey: "personal.title", DescKey: "personal.description"},
	{Path: "/guestbook", Name: "Guestbook", TitleKey: "guestbook.title", DescKey: "guestbook.description"},
	{Path: "/privacy", Name: "Privacy", TitleKey: "privacy.title", DescKey: "privacy.description"},
}

// SEOPageFor returns the SEOPage at path, or Home's when path has none.
func SEOPageFor(p string) SEOPage {
	for _, sp := range SEOPages {
		if sp.Path == p {
			return sp
		}
	}
	return SEOPages[0]
}

// DefaultOGImage is the social preview image used when none is set.
const DefaultOGImage = "/images/heading.png"

// OG is what a link to a page shows when shared: the values of its Open
// Graph and Twitter tags. The public <head> and the admin preview both use it.
type OG struct {
	Title, Description string
	URL, Host          string
	Type, Locale       string
	SiteName           string
	Image, ImageAlt    string // Image is absolute
	ImageType          string // "" when the extension is unknown
	// ImageWidth / ImageHeight are known only for the built-in image.
	ImageWidth, ImageHeight string
	Twitter                 string // @handle
}

// OGFor builds the social preview of p in s's language.
func OGFor(p Page, s *content.Snapshot) OG {
	img := s.Settings.OGImage
	if img == "" {
		img = DefaultOGImage
	}
	og := OG{
		Title:       p.title(s),
		Description: p.description(s),
		URL:         p.URL(),
		Host:        ogHost(),
		Type:        p.ogType(),
		Locale:      p.Lang.Locale(),
		SiteName:    s.T("site.og_site_name"),
		Image:       absURL(img),
		ImageAlt:    s.T("site.og_image_alt"),
		ImageType:   imageTypes[strings.ToLower(path.Ext(img))],
		Twitter:     "@omareloui",
	}
	if img == DefaultOGImage {
		og.ImageWidth, og.ImageHeight = "1200", "630"
	}
	return og
}

var imageTypes = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
}

// absURL makes a site path absolute; full URLs are kept.
func absURL(u string) string {
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		return u
	}
	if !strings.HasPrefix(u, "/") {
		u = "/" + u
	}
	return siteURL + u
}

func (p Page) ogType() string {
	if p.OGType != "" {
		return p.OGType
	}
	for _, sp := range SEOPages {
		if sp.Path == p.Path && sp.OGType != "" {
			return sp.OGType
		}
	}
	return "website"
}

func (p Page) title(s *content.Snapshot) string {
	if p.Title != "" {
		return p.Title
	}
	return s.T(SEOPageFor(p.Path).TitleKey)
}

func (p Page) description(s *content.Snapshot) string {
	if p.Description != "" {
		return p.Description
	}
	return s.T(SEOPageFor(p.Path).DescKey)
}

// ogHost is the site's domain, as apps print it under a link.
func ogHost() string { return strings.TrimPrefix(siteURL, "https://") }
