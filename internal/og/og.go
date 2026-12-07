package og

import (
	"context"
	"errors"
	"hash/fnv"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/series"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/text"

	"github.com/google/uuid"
)

type (
	Resolver interface {
		Resolve(ctx context.Context, requestPath string) Meta
		Withheld(ctx context.Context, requestPath string) Meta
	}

	resolver struct {
		fanficRepo    repository.FanficRepository
		userRepo      repository.UserRepository
		categoryRepo  repository.CategoryRepository
		characterRepo repository.CharacterRepository
		announcements repository.AnnouncementRepository
		seriesSvc     series.Service
		settingsSvc   settings.Service
	}

	Meta struct {
		Title       string
		Description string
		Type        string
		Image       string
		ImageAlt    string
		ImageWidth  int
		ImageHeight int
		WideImage   bool
		Canonical   string
		Robots      string
	}
)

const (
	IndexRobots        = "index, follow, noai, noimageai"
	HiddenRobots       = "noindex, nofollow, noai, noimageai"
	maxDescRunes       = 200
	maxDescClipRunes   = 197
	publicVisibility   = "public"
	unlistedVisibility = "unlisted"
	anonymousWriter    = "Anonymous"
	editSuffix         = "/edit"
	homePath           = "/"
	storiesSegment     = "stories"
	articleType        = "article"
	StoryCardPath      = "/og-image/stories/"
	CharacterPath      = "/og-image/characters/"
	SeriesCoverPath    = "/og-image/series/"
	UniverseCoverPath  = "/og-image/universes/"
	storyCardExt       = ".jpg"

	builtinImagePath   = "/Featherine.jpg"
	builtinImageWidth  = 2000
	builtinImageHeight = 1500
)

var (
	adultRatings = []string{"mature", "explicit"}
	ratingNames  = map[string]string{"mature": "Mature", "explicit": "Explicit"}
)

func NewResolver(fanficRepo repository.FanficRepository, userRepo repository.UserRepository, categoryRepo repository.CategoryRepository, characterRepo repository.CharacterRepository, announcements repository.AnnouncementRepository, seriesSvc series.Service, settingsSvc settings.Service) Resolver {
	return &resolver{fanficRepo: fanficRepo, userRepo: userRepo, categoryRepo: categoryRepo, characterRepo: characterRepo, announcements: announcements, seriesSvc: seriesSvc, settingsSvc: settingsSvc}
}

func (r *resolver) Resolve(ctx context.Context, requestPath string) Meta {
	cleaned := path.Clean("/" + requestPath)
	base := strings.TrimRight(r.settingsSvc.Get(ctx, config.SettingBaseURL), "/")
	site := r.settingsSvc.Get(ctx, config.SettingSiteName)

	meta := r.pageMeta(ctx, cleaned, base, site)
	if meta.Image != "" {
		return meta
	}

	meta.ImageAlt = site

	if custom := r.settingsSvc.Get(ctx, config.SettingOGDefaultImage); custom != "" {
		meta.Image = absoluteURL(base, custom)
		meta.WideImage = true

		return meta
	}

	meta.Image = base + builtinImagePath
	meta.ImageWidth = builtinImageWidth
	meta.ImageHeight = builtinImageHeight

	return meta
}

func (r *resolver) Withheld(ctx context.Context, requestPath string) Meta {
	page := r.Resolve(ctx, requestPath)

	meta := r.Resolve(ctx, homePath)
	meta.Canonical = page.Canonical
	meta.Robots = page.Robots

	return meta
}

func StoryPath(requestPath string) bool {
	segments := strings.Split(strings.Trim(path.Clean("/"+requestPath), "/"), "/")

	return len(segments) >= 2 && segments[0] == storiesSegment
}

func (r *resolver) pageMeta(ctx context.Context, cleaned, base, site string) Meta {
	meta := Meta{Canonical: base + cleaned, Robots: IndexRobots}

	if isPrivate(cleaned) {
		meta.Robots = HiddenRobots
		return meta
	}

	segments := strings.Split(strings.Trim(cleaned, "/"), "/")
	if len(segments) >= 2 {
		switch segments[0] {
		case "stories":
			return r.storyMeta(ctx, meta, base, site, segments[1])
		case "users":
			return r.profileMeta(ctx, meta, base, site, segments[1])
		case "universes":
			return r.universeMeta(ctx, meta, base, site, segments[1])
		case "series":
			return r.seriesMeta(ctx, meta, base, site, segments[1])
		case "characters":
			return r.characterMeta(ctx, meta, base, site, segments[1])
		case "announcements":
			return r.announcementMeta(ctx, meta, site, segments[1])
		}
	}

	for _, candidate := range staticPages {
		if candidate.path == cleaned && candidate.title != "" {
			meta.Title = candidate.title + " | " + site
			meta.Description = candidate.description
		}
	}

	return meta
}

func isPrivate(cleaned string) bool {
	if strings.HasSuffix(cleaned, editSuffix) {
		return true
	}

	return slices.ContainsFunc(privatePrefixes, func(prefix string) bool {
		return cleaned == prefix || strings.HasPrefix(cleaned, prefix+"/")
	})
}

func hidden(meta Meta) Meta {
	meta.Robots = HiddenRobots

	return meta
}

func linkPreviewed(story *model.Fanfic) bool {
	return story != nil && story.Status != model.FanficStatusDraft &&
		(story.Visibility == publicVisibility || story.Visibility == unlistedVisibility)
}

func byline(story *model.Fanfic) string {
	if story.Anonymous {
		return anonymousWriter
	}

	if story.Author.DisplayName == "" {
		return story.Author.Username
	}

	return story.Author.DisplayName
}

func (r *resolver) storyMeta(ctx context.Context, meta Meta, base, site, rawID string) Meta {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return hidden(meta)
	}

	story, err := r.fanficRepo.GetByID(ctx, id)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("og: story meta left out")
		return hidden(meta)
	}
	if !linkPreviewed(story) {
		return hidden(meta)
	}
	if story.Visibility == unlistedVisibility {
		meta.Robots = HiddenRobots
	}

	author := byline(story)
	meta.Title = story.Title + " by " + author + " | " + site
	meta.Type = articleType
	meta.Image = base + StoryCardPath + story.ID.String() + storyCardExt + "?v=" + version(story.UpdatedAt)
	meta.ImageAlt = "“" + story.Title + "” by " + author + ", on " + site
	meta.ImageWidth = CardWidth
	meta.ImageHeight = CardHeight

	if slices.Contains(adultRatings, story.Rating) {
		meta.Description = "A story rated " + ratingNames[story.Rating] + " on " + site + "."
		return meta
	}

	meta.Description = truncateDesc(richtext.PlainText(story.Summary))

	return meta
}

func (r *resolver) profileMeta(ctx context.Context, meta Meta, base, site, username string) Meta {
	member, err := r.userRepo.GetByUsername(ctx, username)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("og: profile meta left out")
		return hidden(meta)
	}
	if member == nil {
		return hidden(meta)
	}

	name := member.DisplayLabel()
	meta.Title = name + " (@" + member.Username + ") | " + site
	meta.Description = truncateDesc(richtext.PlainText(member.Bio))
	if meta.Description == "" {
		meta.Description = name + "'s stories, series and universes on " + site + "."
	}
	if member.AvatarURL != "" {
		meta.Image = absoluteURL(base, member.AvatarURL)
	}

	return meta
}

func (r *resolver) universeMeta(ctx context.Context, meta Meta, base, site, rawID string) Meta {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return hidden(meta)
	}

	universe, err := r.categoryRepo.GetByID(ctx, id)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("og: universe meta left out")
		return hidden(meta)
	}
	if universe == nil || universe.Kind != model.CategoryKindUniverse || universe.Universe == nil {
		return hidden(meta)
	}

	meta.Title = universe.Name + " | " + site
	meta.Description = truncateDesc(universe.Universe.Tagline)
	if meta.Description == "" {
		meta.Description = truncateDesc(richtext.PlainText(universe.Universe.Overview))
	}

	if cover := universe.Universe.Cover.URL; cover != "" {
		meta.Image = pictureURL(base, UniverseCoverPath, universe.ID, cover)
		meta.ImageAlt = universe.Name
	}

	return meta
}

func (r *resolver) seriesMeta(ctx context.Context, meta Meta, base, site, rawID string) Meta {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return hidden(meta)
	}

	found, err := r.seriesSvc.Get(ctx, id, spec.Reader{})
	if errors.Is(err, series.ErrNotFound) {
		return hidden(meta)
	}
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("og: series meta left out")
		return hidden(meta)
	}

	author := found.Author.DisplayName
	if author == "" {
		author = found.Author.Username
	}
	meta.Title = found.Title + " by " + author + " | " + site
	meta.Description = truncateDesc(richtext.PlainText(found.Summary))
	if meta.Description == "" {
		meta.Description = "A series by " + author + " on " + site + "."
	}

	if found.CoverImageURL != "" {
		meta.Image = pictureURL(base, SeriesCoverPath, found.ID, found.CoverImageURL)
		meta.ImageAlt = found.Title
	}

	return meta
}

func (r *resolver) characterMeta(ctx context.Context, meta Meta, base, site, rawID string) Meta {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return hidden(meta)
	}

	character, err := r.characterRepo.GetByID(ctx, id)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("og: character meta left out")
		return hidden(meta)
	}
	if character == nil {
		return hidden(meta)
	}

	home := r.characterHome(ctx, character)
	meta.Title = character.Name + " | " + site
	if home != "" {
		meta.Title = character.Name + " (" + home + ") | " + site
	}

	about := richtext.PlainText(character.Description)
	if about == "" {
		about = richtext.PlainText(character.Backstory)
	}

	switch {
	case character.IsOriginal && character.Owner != nil:
		meta.Description = truncateDesc(strings.TrimSpace("Original character by " + character.Owner.Username + ". " + about))
	case about != "":
		meta.Description = truncateDesc(about)
	case home != "":
		meta.Description = "A character from " + home + "."
	}

	picture := character.Image.URL
	if picture == "" {
		return meta
	}

	meta.Image = pictureURL(base, CharacterPath, character.ID, picture)
	meta.ImageAlt = character.Name

	return meta
}

func (r *resolver) characterHome(ctx context.Context, character *model.Character) string {
	if character.CategoryID == nil {
		return ""
	}

	home, err := r.categoryRepo.GetByID(ctx, *character.CategoryID)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("og: character's fandom left out")
		return ""
	}
	if home == nil {
		return ""
	}

	return home.Name
}

func (r *resolver) announcementMeta(ctx context.Context, meta Meta, site, rawID string) Meta {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return hidden(meta)
	}

	announcement, err := r.announcements.Get(ctx, id)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("og: announcement meta left out")
		return hidden(meta)
	}

	words, err := richtext.MarkdownText(announcement.Body)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Msg("og: announcement description left out")
	}

	meta.Title = announcement.Title + " | " + site
	meta.Type = articleType
	meta.Description = truncateDesc(words)

	return meta
}

func pictureURL(base, jpegPath string, id uuid.UUID, picture string) string {
	if !strings.HasPrefix(picture, uploadsPrefix) {
		return absoluteURL(base, picture)
	}

	return base + jpegPath + id.String() + storyCardExt + "?v=" + version(picture)
}

func absoluteURL(base, u string) string {
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return u
	}

	return base + u
}

func version(updatedAt string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(updatedAt))

	return strconv.FormatUint(uint64(h.Sum32()), 36)
}

func truncateDesc(desc string) string {
	desc = strings.Join(strings.Fields(desc), " ")
	if utf8.RuneCountInString(desc) <= maxDescRunes {
		return desc
	}

	return text.ClampRunes(desc, maxDescClipRunes) + "..."
}
