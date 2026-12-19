package view

import "github.com/omareloui/portfolio/internal/content"

type ldLang struct {
	Type          string `json:"@type"`
	Name          string `json:"name"`
	AlternateName string `json:"alternateName,omitempty"`
}

// personLD is the schema.org Person JSON-LD (ported from the old SEOTag).
func personLD(s *content.Snapshot) map[string]any {
	jobTitle := s.Settings.JobTitle
	if jobTitle == "" {
		jobTitle = "Senior Software Engineer"
	}
	ld := map[string]any{
		"@context":   "https://schema.org",
		"@type":      "Person",
		"name":       "Omar Eloui",
		"url":        siteURL,
		"sameAs":     []string{"https://github.com/omareloui", "https://linkedin.com/in/omareloui"},
		"jobTitle":   jobTitle,
		"inLanguage": s.Lang.HTMLLang(),
		"alumniOf":   "Ain Shams University",
		"knowsAbout": []string{"Software Development", "Web Development", "Cloud Computing"},
		"birthDate":  "1998-02-12",
		"birthPlace": "Egypt, Cairo",
		"knowsLanguage": []ldLang{
			{"Language", "English", "en"},
			{"Language", "Spanish", "es"},
			{"Language", "Arabic", "ar"},
			{"ComputerLanguage", "Go", "GoLang"},
			{"ComputerLanguage", "JavaScript", ""},
			{"ComputerLanguage", "TypeScript", ""},
			{"ComputerLanguage", "Python", ""},
			{"ComputerLanguage", "CSS", ""},
			{"ComputerLanguage", "HTML", ""},
		},
		"seeks": map[string]any{
			"@type":              "Demand",
			"name":               "Software Development Projects",
			"description":        "Looking for freelance opportunities or projects involving web development, cloud computing, or scalable software solutions.",
			"skills":             []string{"Web Development", "Cloud Computing", "Scalable Software Design"},
			"areaServed":         "Global",
			"availabilityStarts": "2025-01-21",
		},
	}
	if s.Settings.ContactEmail != "" {
		ld["email"] = s.Settings.ContactEmail
	}
	if s.Settings.Phone != "" {
		ld["telephone"] = s.Settings.Phone
	}
	return ld
}
