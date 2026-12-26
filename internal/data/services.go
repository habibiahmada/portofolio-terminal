package data

// GetServices returns the five service offerings per docs/pages.md.
func GetServices() []Service {
	return []Service{
		{
			Number:      "01",
			Category:    "Design",
			Title:       "Responsive web design",
			Description: "I lay pages out phone-first, then scale them up. Wireframes end up as real pages in code, not a Figma file nobody ships.",
		},
		{
			Number:      "02",
			Category:    "Engineering",
			Title:       "Frontend in React and Next.js",
			Description: "Small components, state kept close to where it is used, and loading, empty, and error states written before launch.",
		},
		{
			Number:      "03",
			Category:    "Performance",
			Title:       "Performance and SEO basics",
			Description: "I check pages on a mid-range phone and fix what slows them down: image weight, JavaScript size, and metadata search engines can read.",
		},
		{
			Number:      "04",
			Category:    "Backend",
			Title:       "APIs and databases",
			Description: "REST APIs in Laravel or Node.js on relational databases, with validation at the boundary and roles that match who really uses the app.",
		},
		{
			Number:      "05",
			Category:    "DevOps",
			Title:       "Deployment",
			Description: "Git-based deploys to Vercel, shared hosting, or a VPS with Docker, with preview builds so feedback lands before production.",
		},
	}
}
