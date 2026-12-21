package og

type (
	page struct {
		path        string
		title       string
		description string
	}
)

var (
	staticPages = []page{
		{path: "/", title: "", description: ""},
		{path: "/browse", title: "The card catalogue", description: "Every fandom on the site, filed by kind, and the original universes writers have built here."},
		{path: "/browse/universes", title: "Original universes", description: "Worlds made by writers on the site, with their lore, characters and stories."},
		{path: "/about", title: "About", description: "A library for fanfiction and original fiction where stories are never sold, scraped or used to train AI."},
		{path: "/app", title: "Android app", description: "Read, write and download stories on your phone, and get told when a story you follow has a new chapter."},
		{path: "/help", title: "Help", description: "Everything you can do on the site and where to find it."},
		{path: "/announcements", title: "Announcements", description: "News about the site from the people who run it."},
		{path: "/terms", title: "Terms of use", description: "The agreement for using the library, including the ban on scraping and AI training."},
		{path: "/privacy", title: "Privacy notice", description: "What the library keeps about you, who else is involved and how long anything is kept."},
		{path: "/content-policy", title: "Content policy", description: "What may be posted, how to rate and warn, and how reports are handled."},
	}

	privatePrefixes = []string{
		"/account", "/admin", "/messages", "/notifications", "/shelf", "/stories/new", "/stories/import",
		"/login", "/register", "/forgot-password", "/reset-password", "/verify-email", "/universes/new", "/search",
	}
)

func IndexablePaths() []string {
	paths := make([]string, 0, len(staticPages))
	for _, candidate := range staticPages {
		paths = append(paths, candidate.path)
	}

	return paths
}
