package importer

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/category/character"
	"fanfiction.moe/internal/category/listed"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
)

const (
	maxStoriesPerImport = 500
	maxHomes            = 2
	maxCharacters       = 4
	maxPairingGroups    = 2
	maxTags             = 10
	maxTagRunes         = 30
	maxTitleRunes       = 200
	maxSummaryRunes     = 1250
	maxNotesRunes       = 5000
	defaultLanguage     = "en"
	defaultRating       = "not_rated"
	defaultVisibility   = "public"
	fallbackMediaType   = "other"
	untitled            = "Untitled"
	statusDraft         = "draft"
)

var (
	validRatings = []string{"general", "teen", "mature", "explicit", "not_rated"}

	validWarnings = []string{"none_apply", "choose_not_to_use", "graphic_violence", "major_character_death", "non_con", "underage"}

	trailingQualifier = regexp.MustCompile(`\s*\([^()]*\)\s*$`)
)

type (
	Service interface {
		Import(ctx context.Context, authorID uuid.UUID, req dto.ImportRequest, src engine.Source) (*dto.ImportResponse, error)
		PendingCharacters(ctx context.Context, owner spec.PendingCharacterOwner) (*dto.PendingCharactersResponse, error)
		DismissPendingCharacters(ctx context.Context, owner spec.PendingCharacterOwner) error
	}

	service struct {
		manager       *Manager
		categoryRepo  repository.CategoryRepository
		characterRepo repository.CharacterRepository
		pendingRepo   repository.PendingCharacterRepository
		categorySvc   category.Service
		characterSvc  character.Service
		fanficSvc     fanfic.Service
		listedSvc     listed.Service
	}

	vocabulary struct {
		languages map[string]string
		genres    map[string]string
	}

	homes struct {
		ids      []uuid.UUID
		universe uuid.UUID
		listed   uuid.UUID
	}
)

func NewService(
	manager *Manager,
	categoryRepo repository.CategoryRepository,
	characterRepo repository.CharacterRepository,
	pendingRepo repository.PendingCharacterRepository,
	categorySvc category.Service,
	characterSvc character.Service,
	fanficSvc fanfic.Service,
	listedSvc listed.Service,
) Service {
	return &service{
		manager:       manager,
		categoryRepo:  categoryRepo,
		characterRepo: characterRepo,
		pendingRepo:   pendingRepo,
		categorySvc:   categorySvc,
		characterSvc:  characterSvc,
		fanficSvc:     fanficSvc,
		listedSvc:     listedSvc,
	}
}

func (s *service) PendingCharacters(ctx context.Context, owner spec.PendingCharacterOwner) (*dto.PendingCharactersResponse, error) {
	names, err := s.pendingRepo.ListOfFanfic(ctx, owner)
	if err != nil {
		return nil, err
	}

	if names == nil {
		names = []string{}
	}

	return &dto.PendingCharactersResponse{Names: names}, nil
}

func (s *service) DismissPendingCharacters(ctx context.Context, owner spec.PendingCharacterOwner) error {
	_, err := s.pendingRepo.DeleteOfFanfic(ctx, owner)

	return err
}

func (s *service) keepPendingCharacters(ctx context.Context, pending []spec.PendingCharacter) (int, error) {
	var categories []uuid.UUID
	for _, character := range pending {
		if err := s.pendingRepo.Add(ctx, character); err != nil {
			return 0, err
		}

		if !slices.Contains(categories, character.CategoryID) {
			categories = append(categories, character.CategoryID)
		}
	}

	attached := 0
	for _, categoryID := range categories {
		count, err := s.pendingRepo.AttachIn(ctx, categoryID)
		if err != nil {
			return attached, err
		}
		attached += count
	}

	return attached, nil
}

func (s *service) Import(ctx context.Context, authorID uuid.UUID, req dto.ImportRequest, src engine.Source) (*dto.ImportResponse, error) {
	works, format, err := s.manager.Read(ctx, src)
	if err != nil {
		return nil, err
	}
	if len(works) > maxStoriesPerImport {
		return nil, ErrTooManyStories
	}

	vocab, err := s.vocabulary(ctx)
	if err != nil {
		return nil, err
	}

	resp := &dto.ImportResponse{Format: format, Stories: []dto.ImportedStory{}, Failed: []dto.ImportFailure{}}
	for _, work := range works {
		story, err := s.importWork(ctx, authorID, req.CategoryIDs, vocab, work)
		if err != nil {
			resp.Failed = append(resp.Failed, dto.ImportFailure{Title: workTitle(work), Reason: reasonFor(err)})
			continue
		}
		resp.Stories = append(resp.Stories, story)
	}

	return resp, nil
}

func reasonFor(err error) string {
	known := []error{
		ErrNeedsCategory,
		engine.ErrEmpty,
		fanfic.ErrBodyTooLong,
		fanfic.ErrEmptyBody,
		fanfic.ErrClosedUniverse,
		fanfic.ErrClosedCharacter,
		fanfic.ErrUnknownCategory,
	}
	for _, candidate := range known {
		if errors.Is(err, candidate) {
			return candidate.Error()
		}
	}

	return "it could not be saved"
}

func workTitle(work engine.Work) string {
	if title := strings.TrimSpace(work.Title); title != "" {
		return title
	}

	return untitled
}

func (s *service) vocabulary(ctx context.Context) (vocabulary, error) {
	vocab := vocabulary{languages: map[string]string{}, genres: map[string]string{}}

	languages, err := s.fanficSvc.GetLanguages(ctx)
	if err != nil {
		return vocab, err
	}
	for _, language := range languages {
		vocab.languages[strings.ToLower(language.Code)] = language.Code
		vocab.languages[strings.ToLower(language.Name)] = language.Code
	}

	genres, err := s.fanficSvc.GetGenres(ctx)
	if err != nil {
		return vocab, err
	}
	for _, genre := range genres.Genres {
		vocab.genres[strings.ToLower(genre)] = genre
	}

	return vocab, nil
}

func (v vocabulary) language(raw string) string {
	key := strings.ToLower(strings.TrimSpace(raw))
	if code, ok := v.languages[key]; ok {
		return code
	}

	if base, _, ok := strings.Cut(key, "-"); ok {
		if code, ok := v.languages[base]; ok {
			return code
		}
	}

	return defaultLanguage
}

func (v vocabulary) pickGenres(raw []string, notes *[]string) []string {
	var genres []string
	for _, name := range raw {
		if genre, ok := v.genres[strings.ToLower(strings.TrimSpace(name))]; ok && !slices.Contains(genres, genre) {
			genres = append(genres, genre)
			continue
		}
		*notes = append(*notes, fmt.Sprintf("Left out the genre “%s”, which this site does not list.", name))
	}

	return genres
}

func clip(value string, limit int, label string, notes *[]string) string {
	value = strings.TrimSpace(value)
	if utf8.RuneCountInString(value) <= limit {
		return value
	}

	*notes = append(*notes, fmt.Sprintf("Cut the %s to %d characters.", label, limit))

	return string([]rune(value)[:limit])
}

func pickTags(raw []string, notes *[]string) []string {
	var tags []string
	dropped := 0
	for _, tag := range raw {
		tag = strings.Join(strings.Fields(tag), " ")
		if tag == "" || slices.ContainsFunc(tags, func(t string) bool { return strings.EqualFold(t, tag) }) {
			continue
		}
		if utf8.RuneCountInString(tag) > maxTagRunes || len(tags) >= maxTags {
			dropped++
			continue
		}
		tags = append(tags, tag)
	}

	if dropped > 0 {
		*notes = append(*notes, fmt.Sprintf("Left out %d tags: a story keeps up to %d, each %d characters or fewer.", dropped, maxTags, maxTagRunes))
	}

	return tags
}

func pickWarnings(raw []string) []string {
	var warnings []string
	for _, warning := range raw {
		if slices.Contains(validWarnings, warning) && !slices.Contains(warnings, warning) {
			warnings = append(warnings, warning)
		}
	}

	return warnings
}

func fandomNames(name string) []string {
	candidates := []string{strings.TrimSpace(name)}

	if stripped := strings.TrimSpace(trailingQualifier.ReplaceAllString(name, "")); stripped != "" && stripped != candidates[0] {
		candidates = append(candidates, stripped)
	}

	for part := range strings.SplitSeq(name, "|") {
		if part = strings.TrimSpace(trailingQualifier.ReplaceAllString(part, "")); part != "" && !slices.Contains(candidates, part) {
			candidates = append(candidates, part)
		}
	}

	return candidates
}

func (s *service) findFandom(ctx context.Context, authorID uuid.UUID, fandom engine.Fandom) (uuid.UUID, error) {
	names := fandomNames(fandom.Name)
	for _, name := range names {
		id, err := s.categoryRepo.FindMediaByName(ctx, spec.CategoryNameLookup{Name: name, MediaType: fandom.MediaType})
		if err != nil {
			return uuid.Nil, err
		}
		if id != uuid.Nil {
			return id, nil
		}
	}

	return s.listedSvc.FandomForTitleName(ctx, authorID, names)
}

func (s *service) resolveHomes(ctx context.Context, authorID uuid.UUID, defaults []uuid.UUID, work engine.Work, notes *[]string) (homes, error) {
	if work.Universe != "" {
		universes, err := s.categorySvc.ListMyUniverses(ctx, authorID)
		if err != nil {
			return homes{}, err
		}
		for _, universe := range universes {
			if strings.EqualFold(universe.Name, work.Universe) {
				return homes{ids: []uuid.UUID{universe.ID}, universe: universe.ID}, nil
			}
		}

		created, err := s.categorySvc.CreateUniverse(ctx, authorID, dto.CreateUniverseRequest{Name: work.Universe})
		if err != nil {
			return homes{}, err
		}
		*notes = append(*notes, fmt.Sprintf("Started your universe “%s” to hold it.", created.Name))

		return homes{ids: []uuid.UUID{created.ID}, universe: created.ID}, nil
	}

	var ids []uuid.UUID
	for _, fandom := range work.Fandoms {
		if len(ids) >= maxHomes {
			*notes = append(*notes, fmt.Sprintf("Left out the fandom “%s”: a story sits in at most %d.", fandom.Name, maxHomes))
			continue
		}

		id, err := s.findFandom(ctx, authorID, fandom)
		if err != nil {
			return homes{}, err
		}

		if id == uuid.Nil {
			mediaType := fandom.MediaType
			if mediaType == "" {
				mediaType = fallbackMediaType
			}

			created, createErr := s.categorySvc.CreateMedia(ctx, authorID, dto.CreateCategoryRequest{Name: fandom.Name, MediaType: mediaType})
			if createErr != nil {
				*notes = append(*notes, fmt.Sprintf("Could not add the fandom “%s”.", fandom.Name))
				continue
			}
			if !created.AlreadyExisted {
				*notes = append(*notes, fmt.Sprintf("Added the fandom “%s”.", created.Name))
			}
			id = created.ID
		}

		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	if len(ids) == 0 {
		ids = defaults
	}
	if len(ids) == 0 {
		return homes{}, ErrNeedsCategory
	}

	rows, err := s.categoryRepo.ListByIDs(ctx, ids)
	if err != nil {
		return homes{}, err
	}

	place := homes{ids: ids}
	for _, row := range rows {
		if row.FromExternal {
			place.listed = row.ID
			break
		}
	}

	return place, nil
}

func pairingFor(character engine.Character, groups map[int]int) *int {
	if character.PairingGroup == nil {
		return nil
	}

	group, seen := groups[*character.PairingGroup]
	if !seen && len(groups) < maxPairingGroups {
		group = len(groups)
		groups[*character.PairingGroup] = group
		seen = true
	}
	if !seen {
		return nil
	}

	return &group
}

func (s *service) resolveCharacters(ctx context.Context, authorID uuid.UUID, place homes, work engine.Work, notes *[]string) ([]dto.FanficCharacterChoice, []spec.PendingCharacter) {
	var choices []dto.FanficCharacterChoice
	var pending []spec.PendingCharacter
	groups := map[int]int{}
	dropped := 0

	for _, character := range work.Characters {
		if len(choices)+len(pending) >= maxCharacters {
			dropped++
			continue
		}

		id, err := s.characterRepo.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: place.ids, Name: character.Name})
		if err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("character", character.Name).Msg("import: character lookup failed")
			dropped++
			continue
		}

		if id == uuid.Nil && place.listed != uuid.Nil && !character.IsOriginal && place.universe == uuid.Nil {
			name := strings.Join(strings.Fields(character.Name), " ")
			if name != "" && !slices.ContainsFunc(pending, func(p spec.PendingCharacter) bool { return strings.EqualFold(p.Name, name) }) {
				pending = append(pending, spec.PendingCharacter{CategoryID: place.listed, Name: name, PairingGroup: pairingFor(character, groups)})
			}
			continue
		}

		if id == uuid.Nil {
			destination := place.ids[0]
			original := character.IsOriginal || place.universe != uuid.Nil
			if place.universe != uuid.Nil {
				destination = place.universe
			}

			created, createErr := s.characterSvc.Create(ctx, authorID, destination, dto.CreateCharacterRequest{Name: character.Name, IsOriginal: original})
			if createErr != nil {
				dropped++
				continue
			}
			if !original {
				*notes = append(*notes, fmt.Sprintf("Added the character “%s”.", created.Name))
			}
			id = created.ID
		}

		if slices.ContainsFunc(choices, func(c dto.FanficCharacterChoice) bool { return c.ID == id }) {
			continue
		}

		choices = append(choices, dto.FanficCharacterChoice{ID: id, PairingGroup: pairingFor(character, groups)})
	}

	if dropped > 0 {
		*notes = append(*notes, fmt.Sprintf("Left out %d characters: a story lists up to %d.", dropped, maxCharacters))
	}

	members := map[int]int{}
	for _, choice := range choices {
		if choice.PairingGroup != nil {
			members[*choice.PairingGroup]++
		}
	}
	for _, character := range pending {
		if character.PairingGroup != nil {
			members[*character.PairingGroup]++
		}
	}
	for i, choice := range choices {
		if choice.PairingGroup != nil && members[*choice.PairingGroup] < 2 {
			choices[i].PairingGroup = nil
		}
	}
	for i, character := range pending {
		if character.PairingGroup != nil && members[*character.PairingGroup] < 2 {
			pending[i].PairingGroup = nil
		}
	}

	return choices, pending
}

func (s *service) abandon(ctx context.Context, id, authorID uuid.UUID, cause error) error {
	if err := s.fanficSvc.DeleteFanfic(context.WithoutCancel(ctx), id, authorID); err != nil {
		return errors.Join(cause, fmt.Errorf("remove the half-imported story %s: %w", id, err))
	}

	return cause
}

func (s *service) importWork(ctx context.Context, authorID uuid.UUID, defaults []uuid.UUID, vocab vocabulary, work engine.Work) (dto.ImportedStory, error) {
	if len(work.Chapters) == 0 {
		return dto.ImportedStory{}, engine.ErrEmpty
	}

	notes := []string{}

	place, err := s.resolveHomes(ctx, authorID, defaults, work, &notes)
	if err != nil {
		return dto.ImportedStory{}, err
	}

	rating := work.Rating
	if !slices.Contains(validRatings, rating) {
		rating = defaultRating
	}

	visibility := work.Visibility
	if visibility != "public" && visibility != "registered" {
		visibility = defaultVisibility
	}

	characters, pending := s.resolveCharacters(ctx, authorID, place, work, &notes)

	first := work.Chapters[0]
	req := dto.CreateFanficRequest{
		Title:         clip(workTitle(work), maxTitleRunes, "title", &notes),
		Summary:       clip(work.Summary, maxSummaryRunes, "summary", &notes),
		Notes:         clip(work.Notes, maxNotesRunes, "notes", &notes),
		Rating:        rating,
		Warnings:      pickWarnings(work.Warnings),
		Language:      vocab.language(work.Language),
		Status:        statusDraft,
		IsOneshot:     work.IsOneshot,
		Visibility:    visibility,
		AllowDownload: work.AllowDownload,
		CategoryIDs:   place.ids,
		Characters:    characters,
		Genres:        vocab.pickGenres(work.Genres, &notes),
		Tags:          pickTags(work.Tags, &notes),
		Body:          first.Body,
		ChapterTitle:  clip(first.Title, maxTitleRunes, "chapter title", &notes),
	}

	id, err := s.fanficSvc.CreateFanfic(ctx, authorID, req)
	if err != nil {
		return dto.ImportedStory{}, err
	}

	for _, chapter := range work.Chapters[1:] {
		_, err := s.fanficSvc.CreateChapter(ctx, id, authorID, dto.CreateChapterRequest{
			Title: clip(chapter.Title, maxTitleRunes, "chapter title", &notes),
			Body:  chapter.Body,
		})
		if err != nil {
			return dto.ImportedStory{}, s.abandon(ctx, id, authorID, err)
		}
	}

	if len(pending) > 0 {
		for i := range pending {
			pending[i].FanficID = id
		}

		attached, err := s.keepPendingCharacters(ctx, pending)
		if err != nil {
			return dto.ImportedStory{}, s.abandon(ctx, id, authorID, err)
		}

		if waiting := len(pending) - attached; waiting > 0 {
			subject := "characters are"
			if waiting == 1 {
				subject = "character is"
			}

			notes = append(notes, fmt.Sprintf("%d %s waiting for the fandom's character list. Any that cannot be matched are listed on the draft for you to pick.", waiting, subject))
		}
	}

	if work.Cover != nil {
		if err := s.keepCover(ctx, id, authorID, work.Cover); err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("fanfic_id", id.String()).Msg("import: cover not kept")
			notes = append(notes, "The cover picture could not be kept.")
		}
	}

	return dto.ImportedStory{ID: id, Title: req.Title, Chapters: len(work.Chapters), Notes: notes}, nil
}

func (s *service) keepCover(ctx context.Context, id, authorID uuid.UUID, cover *engine.Cover) error {
	reader, err := cover.Open()
	if err != nil {
		return err
	}
	defer func() {
		_ = reader.Close()
	}()

	_, err = s.fanficSvc.UploadCoverImage(ctx, id, authorID, cover.Size, reader)

	return err
}
