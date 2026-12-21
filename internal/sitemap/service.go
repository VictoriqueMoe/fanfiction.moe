package sitemap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/og"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
)

type (
	Service interface {
		Index(ctx context.Context) ([]byte, error)
		Pages(ctx context.Context) ([]byte, error)
		Categories(ctx context.Context, file int) ([]byte, error)
		Stories(ctx context.Context, file int) ([]byte, error)
		Robots(ctx context.Context) []byte
		TDMRep(ctx context.Context) ([]byte, error)
		AppLinks(ctx context.Context) ([]byte, error)
	}

	service struct {
		fanficRepo   repository.FanficRepository
		categoryRepo repository.CategoryRepository
		settings     settings.Service
		cache        *cache.Manager
	}

	urlSet struct {
		XMLName   xml.Name `xml:"urlset"`
		Namespace string   `xml:"xmlns,attr"`
		URLs      []entry  `xml:"url"`
	}

	sitemapIndex struct {
		XMLName   xml.Name `xml:"sitemapindex"`
		Namespace string   `xml:"xmlns,attr"`
		Sitemaps  []entry  `xml:"sitemap"`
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

	appLink struct {
		Relation []string      `json:"relation"`
		Target   appLinkTarget `json:"target"`
	}

	appLinkTarget struct {
		Namespace    string   `json:"namespace"`
		PackageName  string   `json:"package_name"`
		Fingerprints []string `json:"sha256_cert_fingerprints"`
	}
)

const (
	SitemapPath    = "/sitemap.xml"
	PagesPath      = "/sitemap/pages.xml"
	CategoriesPath = "/sitemap/categories/:" + FileParam + ".xml"
	StoriesPath    = "/sitemap/stories/:" + FileParam + ".xml"
	FileParam      = "file"
	RobotsPath     = "/robots.txt"
	TDMRepPath     = "/.well-known/tdmrep.json"
	AppLinksPath   = "/.well-known/assetlinks.json"

	appPackage      = "moe.fanfiction.app"
	appNamespace    = "android_app"
	appLinkRelation = "delegate_permission/common.handle_all_urls"

	sitemapNamespace = "http://www.sitemaps.org/schemas/sitemap/0.9"
	urlsPerFile      = 50000
	maxFile          = math.MaxInt32 / urlsPerFile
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

func NewService(fanficRepo repository.FanficRepository, categoryRepo repository.CategoryRepository, settingsSvc settings.Service, cacheMgr *cache.Manager) Service {
	return &service{fanficRepo: fanficRepo, categoryRepo: categoryRepo, settings: settingsSvc, cache: cacheMgr}
}

func (s *service) baseURL(ctx context.Context) string {
	return strings.TrimRight(s.settings.Get(ctx, config.SettingBaseURL), "/")
}

func (s *service) Index(ctx context.Context) ([]byte, error) {
	return s.cache.Load(ctx, cache.Sitemap.Key("index"), func(ctx context.Context) ([]byte, error) {
		categories, err := s.categoryRepo.CountSitemap(ctx)
		if err != nil {
			return nil, err
		}

		starts, err := s.storyStarts(ctx)
		if err != nil {
			return nil, err
		}

		base := s.baseURL(ctx)
		index := sitemapIndex{Namespace: sitemapNamespace, Sitemaps: []entry{{Location: base + PagesPath}}}
		for file := range filesFor(categories) {
			index.Sitemaps = append(index.Sitemaps, entry{Location: base + strings.Replace(CategoriesPath, ":"+FileParam, strconv.Itoa(file), 1)})
		}
		for file := range len(starts) {
			index.Sitemaps = append(index.Sitemaps, entry{Location: base + strings.Replace(StoriesPath, ":"+FileParam, strconv.Itoa(file), 1)})
		}

		return encode(index)
	})
}

func (s *service) Pages(ctx context.Context) ([]byte, error) {
	base := s.baseURL(ctx)
	set := urlSet{Namespace: sitemapNamespace}
	for _, indexable := range og.IndexablePaths() {
		set.URLs = append(set.URLs, entry{Location: base + indexable})
	}

	return encode(set)
}

func (s *service) storyStarts(ctx context.Context) ([]model.SitemapStart, error) {
	return s.cache.Load(ctx, cache.Sitemap.Key("story-starts"), func(ctx context.Context) ([]model.SitemapStart, error) {
		return s.fanficRepo.ListSitemapStarts(ctx, urlsPerFile)
	})
}

func (s *service) Categories(ctx context.Context, file int) ([]byte, error) {
	return s.file(ctx, "categories", file, func(ctx context.Context, base string) ([]entry, error) {
		categories, err := s.categoryRepo.ListSitemap(ctx, urlsPerFile, file*urlsPerFile)
		if err != nil {
			return nil, err
		}

		entries := make([]entry, 0, len(categories))
		for _, category := range categories {
			prefix := "/categories/"
			if category.Kind == model.CategoryKindUniverse {
				prefix = "/universes/"
			}
			entries = append(entries, entry{Location: base + prefix + category.ID.String()})
		}

		return entries, nil
	})
}

func (s *service) Stories(ctx context.Context, file int) ([]byte, error) {
	return s.file(ctx, "stories", file, func(ctx context.Context, base string) ([]entry, error) {
		starts, err := s.storyStarts(ctx)
		if err != nil {
			return nil, err
		}
		if file >= len(starts) {
			return nil, nil
		}

		stories, err := s.fanficRepo.ListSitemap(ctx, starts[file], urlsPerFile)
		if err != nil {
			return nil, err
		}

		entries := make([]entry, 0, len(stories))
		for _, story := range stories {
			entries = append(entries, entry{
				Location:     base + "/stories/" + story.ID.String(),
				LastModified: story.EditedAt.UTC().Format(dateLayout),
			})
		}

		return entries, nil
	})
}

func (s *service) file(ctx context.Context, name string, file int, list func(ctx context.Context, base string) ([]entry, error)) ([]byte, error) {
	if file < 0 || file > maxFile {
		return nil, ErrNoSuchFile
	}

	return s.cache.Load(ctx, cache.Sitemap.Key(name, strconv.Itoa(file)), func(ctx context.Context) ([]byte, error) {
		entries, err := list(ctx, s.baseURL(ctx))
		if err != nil {
			return nil, err
		}
		if len(entries) == 0 {
			return nil, ErrNoSuchFile
		}

		return encode(urlSet{Namespace: sitemapNamespace, URLs: entries})
	})
}

func filesFor(count int) int {
	return (count + urlsPerFile - 1) / urlsPerFile
}

func encode(document any) ([]byte, error) {
	body, err := xml.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode the sitemap: %w", err)
	}

	out := append([]byte(xml.Header), body...)

	return append(out, '\n'), nil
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

func (s *service) AppLinks(ctx context.Context) ([]byte, error) {
	links := []appLink{}

	fingerprints, err := signingKeys(s.settings.Get(ctx, config.SettingAppSigningKey))
	if err != nil {
		return nil, fmt.Errorf("read the app signing key: %w", err)
	}

	if len(fingerprints) > 0 {
		links = append(links, appLink{
			Relation: []string{appLinkRelation},
			Target:   appLinkTarget{Namespace: appNamespace, PackageName: appPackage, Fingerprints: fingerprints},
		})
	}

	body, err := json.Marshal(links)
	if err != nil {
		return nil, fmt.Errorf("encode assetlinks: %w", err)
	}

	return body, nil
}

func SigningKeyValidator(_ context.Context, value string) error {
	if _, err := signingKeys(value); err != nil {
		return &settings.RejectedError{Err: err}
	}

	return nil
}

func signingKeys(value string) ([]string, error) {
	var keys []string

	for field := range strings.FieldsFuncSeq(value, func(r rune) bool { return r == ',' || unicode.IsSpace(r) }) {
		digest, err := hex.DecodeString(strings.ReplaceAll(field, ":", ""))
		if err != nil || len(digest) != sha256.Size {
			return nil, fmt.Errorf("%w: %s", ErrBadSigningKey, field)
		}

		pairs := make([]string, 0, len(digest))
		for _, b := range digest {
			pairs = append(pairs, fmt.Sprintf("%02X", b))
		}

		keys = append(keys, strings.Join(pairs, ":"))
	}

	return keys, nil
}
