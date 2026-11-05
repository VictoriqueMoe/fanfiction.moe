package sitemap

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/og"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
)

type (
	Service interface {
		Sitemap(ctx context.Context) ([]byte, error)
		Robots(ctx context.Context) []byte
		TDMRep(ctx context.Context) ([]byte, error)
	}

	service struct {
		fanficRepo   repository.FanficRepository
		categoryRepo repository.CategoryRepository
		settings     settings.Service
	}

	urlSet struct {
		XMLName   xml.Name `xml:"urlset"`
		Namespace string   `xml:"xmlns,attr"`
		URLs      []entry  `xml:"url"`
	}

	entry struct {
		Location     string `xml:"loc"`
		LastModified string `xml:"lastmod,omitempty"`
	}

	tdmRule struct {
		Location       string `json:"location"`
		TDMReservation int    `json:"tdm-reservation"`
		TDMPolicy      string `json:"tdm-policy"`
	}
)

const (
	SitemapPath = "/sitemap.xml"
	RobotsPath  = "/robots.txt"
	TDMRepPath  = "/.well-known/tdmrep.json"

	sitemapNamespace = "http://www.sitemaps.org/schemas/sitemap/0.9"
	storyLimit       = 45000
	categoryLimit    = 4900
	universeKind     = "universe"
	termsPath        = "/terms"
	dateLayout       = "2006-01-02"
)

var (
	privatePaths = []string{
		"/api/", "/account", "/admin", "/messages", "/notifications", "/shelf", "/stories/new", "/stories/import",
		"/login", "/register", "/forgot-password", "/reset-password", "/verify-email", "/search", "/uploads/",
	}

	aiCrawlers = []string{
		"GPTBot", "ChatGPT-User", "OAI-SearchBot", "ClaudeBot", "Claude-User", "Claude-SearchBot", "anthropic-ai",
		"CCBot", "Google-Extended", "Google-CloudVertexBot", "Applebot-Extended", "Bytespider", "Amazonbot",
		"meta-externalagent", "meta-externalfetcher", "FacebookBot", "PerplexityBot", "Perplexity-User", "cohere-ai",
		"cohere-training-data-crawler", "Diffbot", "Omgilibot", "Timpibot", "PetalBot", "TikTokSpider", "ProRataInc",
		"Novellum", "ImagesiftBot", "YouBot", "AI2Bot", "Ai2Bot-Dolma", "MistralAI-User", "DuckAssistBot",
		"Kangaroo Bot", "PanguBot", "Webzio-Extended", "img2dataset", "Anchor Browser",
	}
)

func NewService(fanficRepo repository.FanficRepository, categoryRepo repository.CategoryRepository, settingsSvc settings.Service) Service {
	return &service{fanficRepo: fanficRepo, categoryRepo: categoryRepo, settings: settingsSvc}
}

func (s *service) baseURL(ctx context.Context) string {
	return strings.TrimRight(s.settings.Get(ctx, config.SettingBaseURL), "/")
}

func (s *service) Sitemap(ctx context.Context) ([]byte, error) {
	base := s.baseURL(ctx)
	set := urlSet{Namespace: sitemapNamespace}

	for _, indexable := range og.IndexablePaths() {
		set.URLs = append(set.URLs, entry{Location: base + indexable})
	}

	categories, err := s.categoryRepo.ListSitemap(ctx, categoryLimit)
	if err != nil {
		return nil, err
	}
	for _, category := range categories {
		prefix := "/categories/"
		if category.Kind == universeKind {
			prefix = "/universes/"
		}
		set.URLs = append(set.URLs, entry{Location: base + prefix + category.ID.String()})
	}

	stories, err := s.fanficRepo.ListSitemap(ctx, storyLimit)
	if err != nil {
		return nil, err
	}
	for _, story := range stories {
		set.URLs = append(set.URLs, entry{
			Location:     base + "/stories/" + story.ID.String(),
			LastModified: story.UpdatedAt.UTC().Format(dateLayout),
		})
	}

	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode the sitemap: %w", err)
	}

	document := append([]byte(xml.Header), body...)

	return append(document, '\n'), nil
}

func (s *service) Robots(ctx context.Context) []byte {
	var b strings.Builder

	b.WriteString("User-agent: *\n")
	b.WriteString("Content-Signal: search=yes, ai-input=no, ai-train=no\n")
	b.WriteString("Allow: /\n")
	for _, private := range privatePaths {
		b.WriteString("Disallow: " + private + "\n")
	}

	b.WriteString("\n")
	for _, crawler := range aiCrawlers {
		b.WriteString("User-agent: " + crawler + "\n")
	}
	b.WriteString("Disallow: /\n\n")
	b.WriteString("Sitemap: " + s.baseURL(ctx) + SitemapPath + "\n")

	return []byte(b.String())
}

func (s *service) TDMRep(ctx context.Context) ([]byte, error) {
	body, err := json.Marshal([]tdmRule{{Location: "/*", TDMReservation: 1, TDMPolicy: s.baseURL(ctx) + termsPath}})
	if err != nil {
		return nil, fmt.Errorf("encode tdmrep: %w", err)
	}

	return body, nil
}
