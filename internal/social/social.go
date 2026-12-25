package social

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

type (
	Platform string

	InvalidError struct {
		Platform Platform
	}

	rule struct {
		pattern  *regexp.Regexp
		reserved []string
		fromLink func(host string, path []string) (string, bool)
		hint     string
	}
)

const (
	X         Platform = "X"
	Bluesky   Platform = "Bluesky"
	Tumblr    Platform = "Tumblr"
	GitHub    Platform = "GitHub"
	Discord   Platform = "Discord"
	Fediverse Platform = "Fediverse"

	maxLinkLength = 300
	invisible     = "\u200b\u200e\u200f\u202a\u202b\u202c\u202d\u202e\u2060\u2066\u2067\u2068\u2069\ufeff"
	hostSource    = `(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z][a-z0-9-]*[a-z0-9]`
)

var (
	hostPattern      = regexp.MustCompile(`(?i)^` + hostSource + `$`)
	safePath         = regexp.MustCompile(`^[A-Za-z0-9/._~%!$&'()*+,;=:@-]+$`)
	otherSites       = []string{"facebook.com", "instagram.com", "tiktok.com", "youtube.com"}
	fediverseName    = regexp.MustCompile(`(?i)^[a-z0-9_](?:[a-z0-9_.-]*[a-z0-9_])?$`)
	fediverseAccount = regexp.MustCompile(`(?i)^([a-z0-9_](?:[a-z0-9_.-]*[a-z0-9_])?)@(` + hostSource + `)$`)

	rules = map[Platform]rule{
		X: {
			pattern:  regexp.MustCompile(`(?i)^[a-z0-9_]{1,15}$`),
			reserved: []string{"compose", "explore", "hashtag", "home", "i", "intent", "jobs", "login", "messages", "notifications", "search", "settings", "share", "signup", "tos"},
			fromLink: fromX,
			hint:     "enter your X username, such as @you, or the link to your X profile",
		},
		Bluesky: {
			pattern:  hostPattern,
			fromLink: fromBluesky,
			hint:     "enter your full Bluesky handle, such as @you.bsky.social, or the link to your Bluesky profile",
		},
		Tumblr: {
			pattern:  regexp.MustCompile(`(?i)^[a-z0-9](?:[a-z0-9-]{0,30}[a-z0-9])?$`),
			reserved: []string{"about", "assets", "blog", "communities", "dashboard", "explore", "followers", "following", "help", "inbox", "join", "likes", "login", "new", "policy", "privacy", "register", "search", "settings", "static", "tagged", "view", "www"},
			fromLink: fromTumblr,
			hint:     "enter your Tumblr blog name, or the link to your blog",
		},
		GitHub: {
			pattern:  regexp.MustCompile(`(?i)^[a-z0-9][a-z0-9_-]{0,38}$`),
			reserved: []string{"about", "apps", "collections", "enterprise", "explore", "features", "issues", "login", "marketplace", "notifications", "orgs", "pricing", "pulls", "search", "settings", "signup", "sponsors", "stars", "topics", "trending", "users"},
			fromLink: fromGitHub,
			hint:     "enter your GitHub username, or the link to your GitHub profile",
		},
		Discord: {
			pattern:  regexp.MustCompile(`^(?:[a-z0-9_.]{2,32}|[^@#:]{2,32}#[0-9]{4})$`),
			fromLink: fromDiscord,
			hint:     "enter your Discord username, not a link or an invite",
		},
		Fediverse: {
			hint: "enter your full Fediverse handle, such as @you@mastodon.social, or the link to your profile",
		},
	}
)

func (e InvalidError) Error() string {
	return rules[e.Platform].hint
}

func Normalise(platform Platform, raw string) (string, error) {
	written := strings.TrimSpace(strings.Trim(strings.TrimSpace(raw), invisible))
	if written == "" {
		return "", nil
	}

	account, ok := "", false
	if platform == Fediverse {
		account, ok = fediverse(written)
	} else {
		account, ok = username(rules[platform], written)
	}

	if !ok {
		return "", InvalidError{Platform: platform}
	}

	if platform == Discord && !strings.Contains(account, "#") {
		return strings.ToLower(account), nil
	}

	return account, nil
}

func username(r rule, written string) (string, bool) {
	name := strings.TrimLeft(written, "@")

	if link, ok := parseLink(name); ok {
		if found, known := r.fromLink(host(link), segments(link)); known {
			name = strings.TrimLeft(found, "@")
			if slices.Contains(r.reserved, strings.ToLower(name)) {
				return "", false
			}
		}
	}

	if r.pattern.MatchString(name) {
		return name, true
	}

	return name, r.pattern.MatchString(strings.ToLower(name))
}

func parseLink(written string) (*url.URL, bool) {
	if !strings.Contains(written, "://") {
		written = "https://" + written
	}

	link, err := url.Parse(written)
	if err != nil || (link.Scheme != "https" && link.Scheme != "http") || link.User != nil {
		return nil, false
	}

	return link, true
}

func host(link *url.URL) string {
	return strings.TrimPrefix(strings.ToLower(link.Hostname()), "www.")
}

func segments(link *url.URL) []string {
	return strings.FieldsFunc(link.Path, func(r rune) bool {
		return r == '/'
	})
}

func first(path []string) string {
	if len(path) == 0 {
		return ""
	}

	return path[0]
}

func fromX(host string, path []string) (string, bool) {
	switch host {
	case "x.com", "twitter.com", "mobile.x.com", "mobile.twitter.com", "m.twitter.com":
		return first(path), true
	}

	return "", false
}

func fromBluesky(host string, path []string) (string, bool) {
	if strings.HasSuffix(host, ".bsky.social") {
		return host, true
	}

	if host != "bsky.app" {
		return "", false
	}

	if len(path) < 2 || path[0] != "profile" {
		return "", true
	}

	return path[1], true
}

func fromTumblr(host string, path []string) (string, bool) {
	if host == "at.tumblr.com" {
		return first(path), true
	}

	if blog, ok := strings.CutSuffix(host, ".tumblr.com"); ok {
		return blog, true
	}

	if host != "tumblr.com" {
		return "", false
	}

	if first(path) == "blog" {
		path = path[1:]
		if first(path) == "view" && len(path) > 1 {
			path = path[1:]
		}
	}

	return first(path), true
}

func fromGitHub(host string, path []string) (string, bool) {
	if host != "github.com" {
		return "", false
	}

	if len(path) > 1 && (path[0] == "users" || path[0] == "stars") {
		return path[1], true
	}

	return first(path), true
}

func fromDiscord(host string, _ []string) (string, bool) {
	switch host {
	case "discord.com", "discord.gg", "discordapp.com":
		return "", true
	}

	return "", false
}

func fediverse(written string) (string, bool) {
	name := strings.TrimLeft(written, "@")
	if account, ok := fediverseHandle(name); ok {
		return account, true
	}

	link, ok := parseLink(name)
	if !ok || len(written) > maxLinkLength || !hostPattern.MatchString(link.Hostname()) || elsewhere(link) {
		return "", false
	}

	path := segments(link)
	if len(path) == 0 {
		return "", false
	}

	if tail, found := strings.CutPrefix(path[0], "@"); found && link.Port() == "" {
		if account, ok := fediverseHandle(tail); ok {
			return account, true
		}
		if !fediverseName.MatchString(tail) {
			return "", false
		}

		return fediverseHandle(tail + "@" + link.Hostname())
	}

	link.Host = strings.ToLower(link.Host)
	link.RawQuery = ""
	link.ForceQuery = false
	link.Fragment = ""
	link.RawFragment = ""

	return link.String(), safePath.MatchString(link.EscapedPath())
}

func fediverseHandle(name string) (string, bool) {
	parts := fediverseAccount.FindStringSubmatch(name)
	if parts == nil {
		return "", false
	}

	server := strings.TrimPrefix(strings.ToLower(parts[2]), "www.")
	if server == "threads.com" {
		server = "threads.net"
	}
	if slices.Contains(otherSites, server) {
		return "", false
	}

	return fmt.Sprintf("@%s@%s", parts[1], server), true
}

func elsewhere(link *url.URL) bool {
	if slices.Contains(otherSites, host(link)) {
		return true
	}

	for _, r := range rules {
		if r.fromLink == nil {
			continue
		}
		if _, known := r.fromLink(host(link), segments(link)); known {
			return true
		}
	}

	return false
}
