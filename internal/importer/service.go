package importer

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/category/listed"
	"fanfiction.moe/internal/character"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/fanfic"
	"fanfiction.moe/internal/importer/engine"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/text"
	"fanfiction.moe/internal/universe"

	"github.com/google/uuid"
)

const (
	maxStoriesPerImport = 500
	maxCategories       = 2
	untitled            = "Untitled"
	unknownMediaType    = "other"
)

var (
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
		userRepo      repository.UserRepository
		universeSvc   universe.Service
		characterSvc  character.Service
		fanficSvc     fanfic.Service
		listedSvc     listed.Service
	}

	vocabulary struct {
		languages map[string]string
		genres    map[string]string
		fallback  string
	}

	storyCategories struct {
		ids        []uuid.UUID
		newFandoms []dto.CreateCategoryRequest
		universe   uuid.UUID
		listed     uuid.UUID
	}

	pickedCategories struct {
		ids         []uuid.UUID
		newFandoms  []dto.CreateCategoryRequest
		newUniverse *dto.CreateUniverseRequest
		noFandom    bool
	}
)

func NewService(
	manager *Manager,
	categoryRepo repository.CategoryRepository,
	characterRepo repository.CharacterRepository,
	pendingRepo repository.PendingCharacterRepository,
	userRepo repository.UserRepository,
	universeSvc universe.Service,
	characterSvc character.Service,
	fanficSvc fanfic.Service,
	listedSvc listed.Service,
) Service {
	return &service{
		manager:       manager,
		categoryRepo:  categoryRepo,
		characterRepo: characterRepo,
		pendingRepo:   pendingRepo,
		userRepo:      userRepo,
		universeSvc:   universeSvc,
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

	vocab, err := s.vocabulary(ctx, authorID)
	if err != nil {
		return nil, err
	}

	picked := &pickedCategories{ids: req.CategoryIDs, newFandoms: req.NewFandoms, newUniverse: req.NewUniverse, noFandom: req.NoFandom}
	resp := &dto.ImportResponse{Format: format, Stories: []dto.ImportedStory{}, Failed: []dto.ImportFailure{}}
	for _, work := range works {
		story, err := s.importWork(ctx, authorID, picked, vocab, work)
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
		fanfic.ErrDeletedUniverse,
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

func (s *service) vocabulary(ctx context.Context, authorID uuid.UUID) (vocabulary, error) {
	vocab := vocabulary{languages: map[string]string{}, genres: map[string]string{}, fallback: fanfic.DefaultLanguage}

	languages, err := s.fanficSvc.GetLanguages(ctx)
	if err != nil {
		return vocab, err
	}
	for _, language := range languages {
		vocab.languages[strings.ToLower(language.Code)] = language.Code
		vocab.languages[strings.ToLower(language.Name)] = language.Code
	}

	author, err := s.userRepo.GetByID(ctx, authorID)
	if err != nil {
		return vocab, err
	}
	if author != nil {
		if code, ok := vocab.languages[strings.ToLower(author.DefaultLanguage)]; ok {
			vocab.fallback = code
		}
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

	return v.fallback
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

func clipFormatted(value string, limit int, label string, notes *[]string) string {
	cleaned, _ := richtext.Simple.Clean(value, richtext.MaxBytes)
	if richtext.TextLength(cleaned) <= limit {
		return cleaned
	}

	*notes = append(*notes, fmt.Sprintf("Cut the %s to %d characters.", label, limit))

	return richtext.FromPlainText(text.ClampRunes(richtext.PlainText(cleaned), limit))
}

func pickTags(raw []string, notes *[]string) []string {
	var tags []string
	dropped := 0
	for _, tag := range raw {
		tag = strings.Join(strings.Fields(tag), " ")
		if tag == "" || slices.ContainsFunc(tags, func(t string) bool { return strings.EqualFold(t, tag) }) {
			continue
		}
		if utf8.RuneCountInString(tag) > fanfic.MaxFanficTagRunes || len(tags) >= fanfic.MaxTags {
			dropped++
			continue
		}
		tags = append(tags, tag)
	}

	if dropped > 0 {
		*notes = append(*notes, fmt.Sprintf("Left out %d tags: a story keeps up to %d, each %d characters or fewer.", dropped, fanfic.MaxTags, fanfic.MaxFanficTagRunes))
	}

	return tags
}

func pickWarnings(raw []string) []string {
	var warnings []string
	for _, warning := range raw {
		if fanfic.ValidWarnings[warning] && !slices.Contains(warnings, warning) {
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

func (s *service) pickedIDs(ctx context.Context, authorID uuid.UUID, picked *pickedCategories, title string, notes *[]string) ([]uuid.UUID, error) {
	if picked.newUniverse == nil {
		return picked.ids, nil
	}

	req := *picked.newUniverse
	if strings.TrimSpace(req.Name) == "" {
		req.Name = title
	}

	created, err := s.universeSvc.Create(ctx, authorID, req)
	if err != nil {
		return nil, err
	}
	*notes = append(*notes, fmt.Sprintf("Started your universe “%s” to hold it.", created.Name))

	picked.ids = []uuid.UUID{created.ID}
	picked.newUniverse = nil

	return picked.ids, nil
}

func (s *service) resolveCategories(ctx context.Context, authorID uuid.UUID, picked *pickedCategories, work engine.Work, notes *[]string) (storyCategories, error) {
	if work.Universe != "" {
		universes, err := s.universeSvc.ListMine(ctx, authorID)
		if err != nil {
			return storyCategories{}, err
		}
		for _, existing := range universes {
			if strings.EqualFold(existing.Name, work.Universe) {
				return storyCategories{ids: []uuid.UUID{existing.ID}, universe: existing.ID}, nil
			}
		}

		created, err := s.universeSvc.Create(ctx, authorID, dto.CreateUniverseRequest{Name: work.Universe})
		if err != nil {
			return storyCategories{}, err
		}
		*notes = append(*notes, fmt.Sprintf("Started your universe “%s” to hold it.", created.Name))

		return storyCategories{ids: []uuid.UUID{created.ID}, universe: created.ID}, nil
	}
	if work.NoFandom {
		return storyCategories{}, nil
	}

	var ids []uuid.UUID
	var newFandoms []dto.CreateCategoryRequest
	for _, fandom := range work.Fandoms {
		if len(ids)+len(newFandoms) >= maxCategories {
			*notes = append(*notes, fmt.Sprintf("Left out the fandom “%s”: a story sits in at most %d.", fandom.Name, maxCategories))
			continue
		}

		id, err := s.findFandom(ctx, authorID, fandom)
		if err != nil {
			return storyCategories{}, err
		}

		if id == uuid.Nil {
			mediaType := fandom.MediaType
			if mediaType == "" {
				mediaType = unknownMediaType
			}
			newFandoms = append(newFandoms, dto.CreateCategoryRequest{Name: strings.TrimSpace(fandom.Name), MediaType: mediaType})
			*notes = append(*notes, fmt.Sprintf("Added the fandom “%s”.", strings.TrimSpace(fandom.Name)))
			continue
		}

		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	if len(ids) == 0 && len(newFandoms) == 0 {
		picks, err := s.pickedIDs(ctx, authorID, picked, workTitle(work), notes)
		if err != nil {
			return storyCategories{}, err
		}

		ids = picks
		newFandoms = picked.newFandoms
	}
	if len(ids) == 0 && len(newFandoms) == 0 && picked.noFandom {
		return storyCategories{}, nil
	}
	if len(ids) == 0 && len(newFandoms) == 0 {
		return storyCategories{}, ErrNeedsCategory
	}
	if len(ids) == 0 {
		return storyCategories{newFandoms: newFandoms}, nil
	}

	rows, err := s.categoryRepo.ListByIDs(ctx, ids)
	if err != nil {
		return storyCategories{}, err
	}

	categories := storyCategories{ids: ids, newFandoms: newFandoms}
	for _, row := range rows {
		if row.FromExternal {
			categories.listed = row.ID
			break
		}
	}

	return categories, nil
}

func nameKey(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

func (s *service) resolveCharacters(ctx context.Context, authorID uuid.UUID, categories storyCategories, work engine.Work, notes *[]string) ([]dto.FanficCharacterChoice, []spec.PendingCharacter, []dto.FanficPairingChoice) {
	var choices []dto.FanficCharacterChoice
	var pending []spec.PendingCharacter
	placed := map[string]int{}
	waiting := map[string]int{}
	dropped := 0

	for _, character := range work.Characters {
		if len(choices)+len(pending) >= fanfic.MaxCharacters {
			dropped++
			continue
		}

		isNamed := func(c dto.FanficCharacterChoice) bool {
			return c.New != nil && strings.EqualFold(c.New.Name, character.Name)
		}

		if len(categories.ids) == 0 && len(categories.newFandoms) > 0 {
			if index := slices.IndexFunc(choices, isNamed); index >= 0 {
				placed[nameKey(character.Name)] = index
				continue
			}

			placed[nameKey(character.Name)] = len(choices)
			choices = append(choices, dto.FanficCharacterChoice{
				New: &dto.NewFanficCharacter{CreateCharacterRequest: dto.CreateCharacterRequest{Name: character.Name, IsOriginal: character.IsOriginal}, NewFandom: new(0)},
			})
			continue
		}

		lookup := spec.CharacterNameLookup{CategoryIDs: categories.ids, Name: character.Name}
		if len(categories.ids) == 0 {
			lookup.OwnerID = &authorID
		}

		id, err := s.characterRepo.FindByName(ctx, lookup)
		if err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("character", character.Name).Msg("import: character lookup failed")
			dropped++
			continue
		}

		if len(categories.ids) == 0 && id == uuid.Nil {
			if index := slices.IndexFunc(choices, isNamed); index >= 0 {
				placed[nameKey(character.Name)] = index
				continue
			}

			placed[nameKey(character.Name)] = len(choices)
			choices = append(choices, dto.FanficCharacterChoice{
				New: &dto.NewFanficCharacter{CreateCharacterRequest: dto.CreateCharacterRequest{Name: character.Name, IsOriginal: true}},
			})
			continue
		}

		if id == uuid.Nil && categories.listed != uuid.Nil && !character.IsOriginal && categories.universe == uuid.Nil {
			name := strings.Join(strings.Fields(character.Name), " ")
			if name != "" && !slices.ContainsFunc(pending, func(p spec.PendingCharacter) bool { return strings.EqualFold(p.Name, name) }) {
				waiting[nameKey(name)] = len(pending)
				pending = append(pending, spec.PendingCharacter{CategoryID: categories.listed, Name: name})
			}
			continue
		}

		if id == uuid.Nil {
			destination := categories.ids[0]
			original := character.IsOriginal || categories.universe != uuid.Nil
			if categories.universe != uuid.Nil {
				destination = categories.universe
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

		if index := slices.IndexFunc(choices, func(c dto.FanficCharacterChoice) bool { return c.ID == id }); index >= 0 {
			placed[nameKey(character.Name)] = index
			continue
		}

		placed[nameKey(character.Name)] = len(choices)
		choices = append(choices, dto.FanficCharacterChoice{ID: id})
	}

	if dropped > 0 {
		*notes = append(*notes, fmt.Sprintf("Left out %d characters: a story lists up to %d.", dropped, fanfic.MaxCharacters))
	}

	var pairings []dto.FanficPairingChoice
	positions := map[string]int{}
	for _, pairing := range work.Pairings {
		var members, later []int
		for _, name := range pairing.Names {
			if index, ok := placed[nameKey(name)]; ok && !slices.Contains(members, index) {
				members = append(members, index)
			}
			if index, ok := waiting[nameKey(name)]; ok {
				later = append(later, index)
			}
		}

		if len(members) < 2 {
			continue
		}

		kind := pairing.Kind
		if !kind.Known() {
			kind = model.PairingRomantic
		}

		position, repeated := positions[spec.PairingKey(kind, members)]
		if !repeated {
			position = len(pairings)
			positions[spec.PairingKey(kind, members)] = position
			pairings = append(pairings, dto.FanficPairingChoice{Kind: string(kind), Side: pairing.Side, Members: members})
		}

		for _, index := range later {
			if !slices.Contains(pending[index].Pairings, position) {
				pending[index].Pairings = append(pending[index].Pairings, position)
			}
		}
	}

	return choices, pending, pairings
}

func (s *service) abandon(ctx context.Context, id, authorID uuid.UUID, cause error) error {
	if err := s.fanficSvc.DeleteFanfic(context.WithoutCancel(ctx), id, authorID); err != nil {
		return errors.Join(cause, fmt.Errorf("remove the half-imported story %s: %w", id, err))
	}

	return cause
}

func (s *service) importWork(ctx context.Context, authorID uuid.UUID, picked *pickedCategories, vocab vocabulary, work engine.Work) (dto.ImportedStory, error) {
	if len(work.Chapters) == 0 {
		return dto.ImportedStory{}, engine.ErrEmpty
	}

	notes := []string{}

	categories, err := s.resolveCategories(ctx, authorID, picked, work, &notes)
	if err != nil {
		return dto.ImportedStory{}, err
	}

	rating := work.Rating
	if !fanfic.ValidRatings[rating] {
		rating = fanfic.DefaultRating
	}

	visibility := work.Visibility
	if !fanfic.ValidVisibility[visibility] {
		visibility = fanfic.DefaultVisibility
	}

	characters, pending, pairings := s.resolveCharacters(ctx, authorID, categories, work, &notes)

	if len(work.Pictures) > 0 {
		moved := s.restorePictures(ctx, authorID, work.Pictures)
		for i, chapter := range work.Chapters {
			work.Chapters[i].Body = richtext.RepointPictures(chapter.Body, moved)
		}
	}

	if waiting := waitingPictures(work.Chapters); waiting == 1 {
		notes = append(notes, "1 picture is waiting for you to upload it, because it linked to another site or could not be brought in. The story's contents shows its chapter, and that chapter's editor lists it.")
	} else if waiting > 1 {
		notes = append(notes, fmt.Sprintf("%d pictures are waiting for you to upload them, because they linked to other sites or could not be brought in. The story's contents shows which chapters, and each chapter's editor lists them.", waiting))
	}

	first := work.Chapters[0]
	req := dto.CreateFanficRequest{
		Title:         clip(workTitle(work), fanfic.MaxTitleRunes, "title", &notes),
		Summary:       clipFormatted(work.Summary, fanfic.MaxSummaryRunes, "summary", &notes),
		Notes:         clipFormatted(work.Notes, fanfic.MaxNotesRunes, "notes", &notes),
		Rating:        rating,
		Warnings:      pickWarnings(work.Warnings),
		Language:      vocab.language(work.Language),
		Status:        model.FanficStatusDraft,
		IsOneshot:     work.IsOneshot,
		Visibility:    visibility,
		AllowDownload: work.AllowDownload,
		Anonymous:     work.Anonymous,
		CategoryIDs:   categories.ids,
		NewFandoms:    categories.newFandoms,
		Characters:    characters,
		Pairings:      pairings,
		Genres:        vocab.pickGenres(work.Genres, &notes),
		Tags:          pickTags(work.Tags, &notes),
		Body:          first.Body,
		ChapterTitle:  clip(first.Title, fanfic.MaxTitleRunes, "chapter title", &notes),
		NotesBefore:   clipFormatted(first.NotesBefore, fanfic.MaxNotesRunes, "chapter notes", &notes),
		NotesAfter:    clipFormatted(first.NotesAfter, fanfic.MaxNotesRunes, "chapter end notes", &notes),
	}
	if work.Cover != nil {
		req.CoverCaption = work.Cover.Caption
	}

	id, err := s.fanficSvc.CreateFanfic(ctx, authorID, req)
	if err != nil {
		return dto.ImportedStory{}, err
	}

	for _, chapter := range work.Chapters[1:] {
		_, err := s.fanficSvc.CreateChapter(ctx, id, authorID, dto.CreateChapterRequest{
			Title:       clip(chapter.Title, fanfic.MaxTitleRunes, "chapter title", &notes),
			Body:        chapter.Body,
			NotesBefore: clipFormatted(chapter.NotesBefore, fanfic.MaxNotesRunes, "chapter notes", &notes),
			NotesAfter:  clipFormatted(chapter.NotesAfter, fanfic.MaxNotesRunes, "chapter end notes", &notes),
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

func (s *service) restorePictures(ctx context.Context, authorID uuid.UUID, pictures []engine.Picture) map[string]string {
	moved := make(map[string]string, len(pictures))
	restored := make(map[string]string, len(pictures))
	for _, picture := range pictures {
		if url, done := restored[picture.File]; done {
			moved[picture.Source] = url
			continue
		}

		url, err := s.restorePicture(ctx, authorID, picture)
		if err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("picture", picture.Source).Msg("import: picture not restored")
		}

		restored[picture.File] = url
		moved[picture.Source] = url
	}

	return moved
}

func (s *service) restorePicture(ctx context.Context, authorID uuid.UUID, picture engine.Picture) (string, error) {
	reader, err := picture.Open()
	if err != nil {
		return "", err
	}
	defer func() {
		_ = reader.Close()
	}()

	return s.fanficSvc.UploadStoryImage(ctx, authorID, picture.Size, reader)
}

func waitingPictures(chapters []engine.Chapter) int {
	waiting := 0
	for _, chapter := range chapters {
		_, sorted := richtext.SortPictures(chapter.Body, fanfic.IsStoryImage)
		waiting += sorted.Waiting
	}

	return waiting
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
