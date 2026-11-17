package fanfic

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/cache"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/character"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	fanficparams "fanfiction.moe/internal/fanfic/params"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/mention"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/subscription"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/viewhash"

	"github.com/google/uuid"
)

const (
	DefaultLanguage     = "en"
	DefaultRating       = "not_rated"
	DefaultVisibility   = "public"
	MaxFanficTagRunes   = 120
	MaxTags             = 200
	maxGenreRunes       = 30
	maxCategories       = 2
	MaxCharacters       = 20
	MaxPairings         = MaxCharacters * (MaxCharacters - 1) / 2
	maxInspirations     = 5
	MaxTitleRunes       = 200
	MaxSummaryRunes     = 1250
	MaxNotesRunes       = 5000
	maxBodyBytes        = 2 << 20
	readingListLimit    = 12
	storySearchLimit    = 1000
	statusInProgress    = "in_progress"
	warningNoneApply    = "none_apply"
	warningNotChosen    = "choose_not_to_use"
	coverSubDir         = "fanfics"
	storyImageSubDir    = "story-images"
	unusedImageLifetime = 24 * time.Hour
)

var (
	ValidRatings = map[string]bool{
		"general": true, "teen": true, "mature": true, "explicit": true, "not_rated": true,
	}

	ValidWarnings = map[string]bool{
		warningNoneApply: true, warningNotChosen: true, "graphic_violence": true,
		"major_character_death": true, "non_con": true, "underage": true,
	}

	ValidVisibility = map[string]bool{
		"public": true, "registered": true,
	}

	storyImageName = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9]+$`)
)

type (
	Viewer struct {
		ID       uuid.UUID
		Identity string
	}

	Service interface {
		CreateFanfic(ctx context.Context, userID uuid.UUID, req dto.CreateFanficRequest) (uuid.UUID, error)
		GetFanfic(ctx context.Context, id uuid.UUID, viewer Viewer) (*dto.FanficDetailResponse, error)
		UpdateFanfic(ctx context.Context, id, userID uuid.UUID, req dto.UpdateFanficRequest) error
		DeleteFanfic(ctx context.Context, id, userID uuid.UUID) error
		StoryForDownload(ctx context.Context, id, viewerID uuid.UUID) (*model.FanficWhole, error)
		CanSeeUpload(ctx context.Context, key string, viewerID uuid.UUID) (bool, error)
		ListFanfics(ctx context.Context, viewerID uuid.UUID, params fanficparams.ListParams) (*dto.FanficListResponse, error)
		ListFanficsByAuthor(ctx context.Context, authorID, viewerID uuid.UUID, search string, page bounds.Page) (*dto.FanficListResponse, error)
		ListReading(ctx context.Context, userID uuid.UUID) (*dto.ReadingListResponse, error)
		ListReadingShelf(ctx context.Context, userID uuid.UUID, finished bool, search string, page bounds.Page) (*dto.FanficListResponse, error)
		RecordReading(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error)
		MarkRead(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error)
		MarkUnread(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error)
		ForgetReading(ctx context.Context, fanficID, userID uuid.UUID) error
		ListFanficsByIDs(ctx context.Context, viewerID uuid.UUID, ids []uuid.UUID) ([]dto.FanficResponse, error)
		GiveKudos(ctx context.Context, fanficID, userID uuid.UUID) error
		TakeBackKudos(ctx context.Context, fanficID, userID uuid.UUID) error
		UploadCoverImage(ctx context.Context, fanficID, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		RemoveCoverImage(ctx context.Context, fanficID, userID uuid.UUID) error
		UploadStoryImage(ctx context.Context, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		KeptStoryImages(ctx context.Context, userID uuid.UUID, urls []string) ([]string, error)
		ExpireUnusedImages(ctx context.Context) (int, error)

		CreateChapter(ctx context.Context, fanficID, userID uuid.UUID, req dto.CreateChapterRequest) (uuid.UUID, error)
		GetChapter(ctx context.Context, fanficID uuid.UUID, chapterNumber int, viewerID uuid.UUID) (*dto.FanficChapterResponse, error)
		UpdateChapter(ctx context.Context, chapterID, userID uuid.UUID, req dto.UpdateChapterRequest) error
		DeleteChapter(ctx context.Context, chapterID, userID uuid.UUID) error

		GetLanguages(ctx context.Context) ([]dto.LanguageResponse, error)
		GetGenres(ctx context.Context) (*dto.GenreListResponse, error)
		AddGenre(ctx context.Context, actorID uuid.UUID, req dto.CreateGenreRequest) error
		SuggestTags(ctx context.Context, viewerID uuid.UUID, search string, page bounds.Page) (*dto.TagSuggestionListResponse, error)

		ListComments(ctx context.Context, fanficID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		ListCommentLikers(ctx context.Context, fanficID, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error)
		ListInspired(ctx context.Context, id, viewerID uuid.UUID, page bounds.Page) (*dto.InspirationListResponse, error)
		CreateComment(ctx context.Context, fanficID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
		ListChapterComments(ctx context.Context, chapterID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		ListChapterCommentLikers(ctx context.Context, chapterID, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error)
		CreateChapterComment(ctx context.Context, chapterID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
		GetChapterRef(ctx context.Context, chapterID, viewerID uuid.UUID) (*dto.ChapterRefResponse, error)
		PruneViews(ctx context.Context) (int64, error)
		CountViews(ctx context.Context)
	}

	service struct {
		fanficRepo      repository.FanficRepository
		searchRepo      repository.SearchRepository
		categoryRepo    repository.CategoryRepository
		characterRepo   repository.CharacterRepository
		categories      category.Service
		characters      character.Service
		userRepo        repository.UserRepository
		auditRepo       repository.AuditLogRepository
		authz           authz.Service
		blockSvc        block.Service
		mentionSvc      mention.Service
		commentSvc      comment.Service
		uploadSvc       upload.Service
		settingsSvc     settings.Service
		contentFilter   *contentfilter.Manager
		viewHasher      *viewhash.Hasher
		kudosRepo       repository.KudosRepository
		bookmarkRepo    repository.BookmarkRepository
		seriesRepo      repository.SeriesRepository
		subscriptions   subscription.Service
		inspirationRepo repository.InspirationRepository
		notification    notification.Service
		cache           *cache.Manager
		now             func() time.Time
	}

	keptChoices struct {
		categories map[uuid.UUID]bool
		characters map[uuid.UUID]bool
	}

	storyCategories struct {
		ids        []uuid.UUID
		rows       map[uuid.UUID]model.Category
		newFandoms []spec.NewMediaCategory
		slots      []fandomSlot
	}

	fandomSlot struct {
		id      uuid.UUID
		created int
	}
)

func NewService(
	fanficRepo repository.FanficRepository,
	searchRepo repository.SearchRepository,
	categoryRepo repository.CategoryRepository,
	characterRepo repository.CharacterRepository,
	categories category.Service,
	characters character.Service,
	userRepo repository.UserRepository,
	auditRepo repository.AuditLogRepository,
	authzSvc authz.Service,
	blockSvc block.Service,
	mentionSvc mention.Service,
	commentSvc comment.Service,
	uploadSvc upload.Service,
	settingsSvc settings.Service,
	contentFilter *contentfilter.Manager,
	viewHasher *viewhash.Hasher,
	kudosRepo repository.KudosRepository,
	bookmarkRepo repository.BookmarkRepository,
	seriesRepo repository.SeriesRepository,
	subscriptions subscription.Service,
	inspirationRepo repository.InspirationRepository,
	notificationSvc notification.Service,
	cacheManager *cache.Manager,
) Service {
	return &service{
		inspirationRepo: inspirationRepo,
		notification:    notificationSvc,
		cache:           cacheManager,
		kudosRepo:       kudosRepo,
		bookmarkRepo:    bookmarkRepo,
		seriesRepo:      seriesRepo,
		subscriptions:   subscriptions,
		fanficRepo:      fanficRepo,
		searchRepo:      searchRepo,
		categoryRepo:    categoryRepo,
		characterRepo:   characterRepo,
		categories:      categories,
		characters:      characters,
		userRepo:        userRepo,
		auditRepo:       auditRepo,
		authz:           authzSvc,
		blockSvc:        blockSvc,
		mentionSvc:      mentionSvc,
		commentSvc:      commentSvc,
		uploadSvc:       uploadSvc,
		settingsSvc:     settingsSvc,
		contentFilter:   contentFilter,
		viewHasher:      viewHasher,
		now:             time.Now,
	}
}

func (s *service) writeAudit(ctx context.Context, entry audit.NewEntry) {
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(entry.Action)).Msg("failed to write audit log")
	}
}

func sanitiseTags(raw []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, t := range raw {
		t = strings.Join(strings.Fields(t), " ")
		lower := strings.ToLower(t)
		if t == "" || seen[lower] {
			continue
		}
		seen[lower] = true
		result = append(result, t)
	}
	return result
}

func validStatus(status string) bool {
	return status == model.FanficStatusDraft || status == statusInProgress || status == model.FanficStatusComplete
}

func checkChapterNotes(rawBefore, rawAfter string) (string, string, error) {
	before := strings.TrimSpace(rawBefore)
	after := strings.TrimSpace(rawAfter)

	if utf8.RuneCountInString(before) > MaxNotesRunes || utf8.RuneCountInString(after) > MaxNotesRunes {
		return "", "", ErrChapterNotesTooLong
	}

	return before, after, nil
}

func (s *service) validateFields(ctx context.Context, raw spec.FanficFields) (spec.FanficFields, error) {
	fields := raw
	fields.Title = strings.TrimSpace(raw.Title)
	fields.Summary = strings.TrimSpace(raw.Summary)
	fields.Notes = strings.TrimSpace(raw.Notes)

	if fields.Title == "" {
		return fields, ErrEmptyTitle
	}
	if utf8.RuneCountInString(fields.Title) > MaxTitleRunes {
		return fields, ErrTitleTooLong
	}
	if utf8.RuneCountInString(fields.Summary) > MaxSummaryRunes {
		return fields, ErrSummaryTooLong
	}
	if utf8.RuneCountInString(fields.Notes) > MaxNotesRunes {
		return fields, ErrNotesTooLong
	}

	fields.Rating = strings.TrimSpace(raw.Rating)
	if fields.Rating == "" {
		fields.Rating = DefaultRating
	}
	if !ValidRatings[fields.Rating] {
		return fields, ErrInvalidRating
	}

	fields.Visibility = strings.TrimSpace(raw.Visibility)
	if fields.Visibility == "" {
		fields.Visibility = DefaultVisibility
	}
	if !ValidVisibility[fields.Visibility] {
		return fields, ErrInvalidVisibility
	}

	fields.Status = strings.TrimSpace(raw.Status)
	if !validStatus(fields.Status) {
		return fields, ErrInvalidStatus
	}

	fields.Language = strings.TrimSpace(raw.Language)
	if fields.Language == "" {
		fields.Language = DefaultLanguage
	}

	languages, err := s.fanficRepo.GetLanguages(ctx)
	if err != nil {
		return fields, err
	}
	if !slices.ContainsFunc(languages, func(l model.Language) bool { return l.Code == fields.Language }) {
		return fields, ErrInvalidLanguage
	}

	return fields, nil
}

func validateWarnings(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return []string{warningNotChosen}, nil
	}

	seen := make(map[string]bool, len(raw))
	warnings := make([]string, 0, len(raw))
	for _, w := range raw {
		if !ValidWarnings[w] {
			return nil, ErrInvalidWarning
		}
		if seen[w] {
			continue
		}
		seen[w] = true
		warnings = append(warnings, w)
	}

	if seen[warningNoneApply] && len(warnings) > 1 {
		return nil, ErrWarningConflict
	}

	return warnings, nil
}

func (s *service) validateGenres(ctx context.Context, raw []string) ([]string, error) {
	genres := make([]string, 0, len(raw))
	if len(raw) == 0 {
		return genres, nil
	}

	known, err := s.fanficRepo.GetGenres(ctx)
	if err != nil {
		return nil, err
	}

	for _, g := range raw {
		if !slices.Contains(known, g) {
			return nil, ErrUnknownGenre
		}
		if !slices.Contains(genres, g) {
			genres = append(genres, g)
		}
	}

	return genres, nil
}

func (s *service) validateTags(ctx context.Context, raw []string) ([]string, error) {
	tags := sanitiseTags(raw)
	if len(tags) > MaxTags {
		return nil, ErrTooManyTags
	}

	for _, t := range tags {
		if utf8.RuneCountInString(t) > MaxFanficTagRunes {
			return nil, ErrTagTooLong
		}
	}

	if len(tags) > 0 {
		if err := s.contentFilter.Check(ctx, tags...); err != nil {
			return nil, err
		}
	}

	return tags, nil
}

func (s *service) resolveCategories(ctx context.Context, authorID uuid.UUID, kept keptChoices, raw []uuid.UUID, requested []dto.CreateCategoryRequest) (storyCategories, error) {
	ids := make([]uuid.UUID, 0, len(raw)+len(requested))
	for _, id := range raw {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	categories := storyCategories{slots: make([]fandomSlot, 0, len(requested))}
	for _, req := range requested {
		fandom, existing, err := s.categories.CheckNewMedia(ctx, authorID, req)
		if err != nil {
			return storyCategories{}, err
		}

		if existing != nil {
			categories.slots = append(categories.slots, fandomSlot{id: existing.ID})
			if !slices.Contains(ids, existing.ID) {
				ids = append(ids, existing.ID)
			}
			continue
		}

		categories.slots = append(categories.slots, fandomSlot{created: len(categories.newFandoms)})
		categories.newFandoms = append(categories.newFandoms, fandom)
	}

	if len(ids)+len(categories.newFandoms) > maxCategories {
		return storyCategories{}, ErrTooManyCategories
	}
	if len(ids) == 0 {
		return categories, nil
	}

	rows, err := s.categoryRepo.ListByIDs(ctx, ids)
	if err != nil {
		return storyCategories{}, err
	}

	categories.rows = make(map[uuid.UUID]model.Category, len(rows))
	for _, row := range rows {
		categories.rows[row.ID] = row
	}

	categories.ids = make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		row, ok := categories.rows[id]
		if !ok {
			return storyCategories{}, ErrUnknownCategory
		}

		closed := row.Kind == model.CategoryKindUniverse && row.Universe != nil &&
			!row.Universe.IsOpen && row.Universe.Owner.ID != authorID
		if closed && !kept.categories[id] {
			return storyCategories{}, ErrClosedUniverse
		}

		deleted := row.Universe != nil && row.Universe.Deleted
		if deleted && !kept.categories[id] {
			return storyCategories{}, ErrDeletedUniverse
		}

		target := id
		if row.MergedInto != nil {
			target = *row.MergedInto
		}

		if !slices.Contains(categories.ids, target) {
			categories.ids = append(categories.ids, target)
		}
	}

	return categories, nil
}

func (s *service) existingCanon(ctx context.Context, parent model.Category, req dto.CreateCharacterRequest) (uuid.UUID, error) {
	if req.IsOriginal || parent.Kind == model.CategoryKindUniverse {
		return uuid.Nil, nil
	}

	name, err := s.categories.CheckName(ctx, req.Name)
	if err != nil {
		return uuid.Nil, err
	}

	id, err := s.characterRepo.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{parent.ID}, Name: name})
	if err != nil || id == uuid.Nil {
		return uuid.Nil, err
	}

	rows, err := s.characterRepo.ListByIDs(ctx, []uuid.UUID{id})
	if err != nil {
		return uuid.Nil, err
	}
	if len(rows) == 0 || rows[0].IsOriginal {
		return uuid.Nil, nil
	}

	return id, nil
}

func (s *service) newCharacter(ctx context.Context, authorID uuid.UUID, categories storyCategories, req dto.NewFanficCharacter) (spec.FanficCharacterChoice, error) {
	if req.NewFandom != nil {
		if *req.NewFandom < 0 || *req.NewFandom >= len(categories.slots) {
			return spec.FanficCharacterChoice{}, ErrUnknownCategory
		}

		slot := categories.slots[*req.NewFandom]
		if slot.id == uuid.Nil {
			character, err := s.characters.CheckNew(ctx, authorID, &model.Category{Kind: model.CategoryKindMedia}, req.CreateCharacterRequest)
			if err != nil {
				return spec.FanficCharacterChoice{}, err
			}

			return spec.FanficCharacterChoice{New: &character, NewFandom: new(slot.created)}, nil
		}

		req.CategoryID = &slot.id
	}

	if req.CategoryID == nil {
		if len(categories.ids)+len(categories.newFandoms) > 0 {
			return spec.FanficCharacterChoice{}, ErrUnknownCategory
		}

		character, err := s.characters.CheckNew(ctx, authorID, nil, req.CreateCharacterRequest)
		if err != nil {
			return spec.FanficCharacterChoice{}, err
		}

		return spec.FanficCharacterChoice{New: &character}, nil
	}

	parent, ok := categories.rows[*req.CategoryID]
	if !ok || parent.MergedInto != nil {
		return spec.FanficCharacterChoice{}, ErrUnknownCategory
	}

	existing, err := s.existingCanon(ctx, parent, req.CreateCharacterRequest)
	if err != nil {
		return spec.FanficCharacterChoice{}, err
	}
	if existing != uuid.Nil {
		return spec.FanficCharacterChoice{CharacterID: existing}, nil
	}

	character, err := s.characters.CheckNew(ctx, authorID, &parent, req.CreateCharacterRequest)
	if err != nil {
		return spec.FanficCharacterChoice{}, err
	}

	return spec.FanficCharacterChoice{New: &character}, nil
}

func belongsIn(characterCategory *uuid.UUID, storyCategories []uuid.UUID) bool {
	if characterCategory == nil {
		return len(storyCategories) == 0
	}

	return slices.Contains(storyCategories, *characterCategory)
}

func (s *service) resolveCharacters(ctx context.Context, authorID uuid.UUID, kept keptChoices, categories storyCategories, raw []dto.FanficCharacterChoice) ([]spec.FanficCharacterChoice, []int, error) {
	if len(raw) > MaxCharacters {
		return nil, nil, ErrTooManyCharacters
	}
	if len(raw) == 0 {
		return nil, nil, nil
	}

	ids := make([]uuid.UUID, 0, len(raw))
	for _, c := range raw {
		if c.New == nil {
			ids = append(ids, c.ID)
		}
	}

	byID := map[uuid.UUID]model.CharacterSummary{}
	if len(ids) > 0 {
		rows, err := s.characterRepo.ListByIDs(ctx, ids)
		if err != nil {
			return nil, nil, err
		}

		for _, row := range rows {
			byID[row.ID] = row
		}
	}

	choices := make([]spec.FanficCharacterChoice, 0, len(raw))
	placed := make([]int, len(raw))
	at := map[uuid.UUID]int{}
	for i, c := range raw {
		if c.New != nil {
			choice, err := s.newCharacter(ctx, authorID, categories, *c.New)
			if err != nil {
				return nil, nil, err
			}

			if choice.CharacterID != uuid.Nil {
				if index, ok := at[choice.CharacterID]; ok {
					placed[i] = index
					continue
				}
				at[choice.CharacterID] = len(choices)
			}

			placed[i] = len(choices)
			choices = append(choices, choice)
			continue
		}

		row, ok := byID[c.ID]
		if !ok {
			return nil, nil, ErrUnknownCharacter
		}

		closed := row.IsOriginal && !row.IsOpen && row.Owner != nil && row.Owner.ID != authorID
		if closed && !kept.characters[row.ID] {
			return nil, nil, ErrClosedCharacter
		}

		target := row.ID
		if row.MergedInto != nil {
			target = *row.MergedInto
		}

		if row.MergedInto == nil && (!belongsIn(row.CategoryID, categories.ids) || (row.CategoryID == nil && len(categories.newFandoms) > 0)) {
			return nil, nil, ErrUnknownCharacter
		}

		if index, ok := at[target]; ok {
			placed[i] = index
			continue
		}
		at[target] = len(choices)

		placed[i] = len(choices)
		choices = append(choices, spec.FanficCharacterChoice{CharacterID: target})
	}

	return choices, placed, nil
}

func resolvePairings(raw []dto.FanficPairingChoice, placed []int) ([]spec.FanficPairingChoice, error) {
	if len(raw) > MaxPairings {
		return nil, ErrTooManyPairings
	}

	pairings := make([]spec.FanficPairingChoice, 0, len(raw))
	seen := map[string]bool{}
	for _, p := range raw {
		kind := model.PairingKind(p.Kind)
		if !kind.Known() {
			return nil, ErrInvalidPairing
		}

		members := make([]int, 0, len(p.Members))
		for _, member := range p.Members {
			if member < 0 || member >= len(placed) {
				return nil, ErrInvalidPairing
			}

			if !slices.Contains(members, placed[member]) {
				members = append(members, placed[member])
			}
		}

		if len(members) < 2 {
			return nil, ErrInvalidPairing
		}

		key := spec.PairingKey(kind, members)
		if seen[key] {
			return nil, ErrDuplicatePairing
		}
		seen[key] = true

		pairings = append(pairings, spec.FanficPairingChoice{Kind: kind, Side: p.Side, Members: members})
	}

	return pairings, nil
}

func (s *service) relations(ctx context.Context, authorID uuid.UUID, kept keptChoices, warnings, genres, tags []string, categoryIDs []uuid.UUID, newFandoms []dto.CreateCategoryRequest, characters []dto.FanficCharacterChoice, pairings []dto.FanficPairingChoice) (spec.FanficRelations, map[uuid.UUID]model.Category, error) {
	checkedWarnings, err := validateWarnings(warnings)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	checkedGenres, err := s.validateGenres(ctx, genres)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	checkedTags, err := s.validateTags(ctx, tags)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	categories, err := s.resolveCategories(ctx, authorID, kept, categoryIDs, newFandoms)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	resolvedCharacters, placed, err := s.resolveCharacters(ctx, authorID, kept, categories, characters)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	resolvedPairings, err := resolvePairings(pairings, placed)
	if err != nil {
		return spec.FanficRelations{}, nil, err
	}

	return spec.FanficRelations{
		Warnings:    checkedWarnings,
		Genres:      checkedGenres,
		Tags:        checkedTags,
		CategoryIDs: categories.ids,
		NewFandoms:  categories.newFandoms,
		Characters:  resolvedCharacters,
		Pairings:    resolvedPairings,
	}, categories.rows, nil
}

func (s *service) announceNewCharacters(ctx context.Context, authorID uuid.UUID, categoryRows map[uuid.UUID]model.Category, asked, saved []spec.FanficCharacterChoice) {
	for i, choice := range asked {
		if choice.New == nil || choice.New.CategoryID == nil {
			continue
		}

		parent, ok := categoryRows[*choice.New.CategoryID]
		if !ok || parent.Kind != model.CategoryKindUniverse {
			continue
		}

		s.subscriptions.CharacterAdded(ctx, subscription.UniverseRef{ID: parent.ID, OwnerID: authorID, Name: parent.Name}, saved[i].CharacterID, choice.New.Name)
	}
}

func sanitiseBody(raw string) (string, richtext.PictureSort, error) {
	body, pictures := richtext.SortPictures(richtext.HTMLPolicy().Sanitize(raw), IsStoryImage)
	body = strings.TrimSpace(body)
	if len(body) > maxBodyBytes {
		return "", richtext.PictureSort{}, ErrBodyTooLong
	}

	return body, pictures, nil
}

func (s *service) ownPicturesOnly(ctx context.Context, body string, pictures richtext.PictureSort, owners ...uuid.UUID) (string, richtext.PictureSort, error) {
	if len(pictures.Kept) == 0 {
		return body, pictures, nil
	}

	owned, err := s.fanficRepo.ListOwnedImages(ctx, spec.ImageOwnership{OwnerIDs: owners, URLs: pictures.Kept})
	if err != nil {
		return "", richtext.PictureSort{}, err
	}

	foreign := map[string]string{}
	for _, url := range pictures.Kept {
		if !slices.Contains(owned, url) {
			foreign[url] = ""
		}
	}
	if len(foreign) == 0 {
		return body, pictures, nil
	}

	body, pictures = richtext.SortPictures(richtext.RepointPictures(body, foreign), IsStoryImage)

	return body, pictures, nil
}

func IsStoryImage(src string) bool {
	name, ok := strings.CutPrefix(src, upload.URLForKey(storyImageSubDir+"/"))

	return ok && storyImageName.MatchString(name)
}

func fanficUpdateDetails(before *model.Fanfic, update spec.FanficUpdate) string {
	var changed []string

	if before.Title != update.Title {
		changed = append(changed, "title")
	}

	if before.Summary != update.Summary {
		changed = append(changed, "summary")
	}

	if before.Notes != update.Notes {
		changed = append(changed, "notes")
	}

	if before.Rating != update.Rating {
		changed = append(changed, "rating")
	}

	if before.Language != update.Language {
		changed = append(changed, "language")
	}

	if before.Status != update.Status {
		changed = append(changed, "status")
	}

	if before.IsOneshot != update.IsOneshot {
		changed = append(changed, "is_oneshot")
	}

	if before.Visibility != update.Visibility {
		changed = append(changed, "visibility")
	}

	if before.AllowDownload != update.AllowDownload {
		changed = append(changed, "allow_download")
	}

	if len(changed) == 0 {
		return "changed=none"
	}

	return "changed=" + strings.Join(changed, ",")
}

func (s *service) CreateFanfic(ctx context.Context, userID uuid.UUID, req dto.CreateFanficRequest) (uuid.UUID, error) {
	if strings.TrimSpace(req.Status) == "" {
		req.Status = statusInProgress
	}

	fields, err := s.validateFields(ctx, spec.FanficFields{
		Title:         req.Title,
		Summary:       req.Summary,
		Notes:         req.Notes,
		Rating:        req.Rating,
		Language:      req.Language,
		Status:        req.Status,
		IsOneshot:     req.IsOneshot,
		Visibility:    req.Visibility,
		AllowDownload: req.AllowDownload,
	})
	if err != nil {
		return uuid.Nil, err
	}

	relations, categoryRows, err := s.relations(ctx, userID, keptChoices{}, req.Warnings, req.Genres, req.Tags, req.CategoryIDs, req.NewFandoms, req.Characters, req.Pairings)
	if err != nil {
		return uuid.Nil, err
	}

	inspirations, err := s.checkInspirations(ctx, uuid.Nil, userID, req.InspiredByIDs)
	if err != nil {
		return uuid.Nil, err
	}

	newFanfic := spec.NewFanfic{UserID: userID, FanficFields: fields, Relations: relations}

	body, pictures, err := sanitiseBody(req.Body)
	if err != nil {
		return uuid.Nil, err
	}

	body, pictures, err = s.ownPicturesOnly(ctx, body, pictures, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if body != "" {
		before, after, err := checkChapterNotes(req.NotesBefore, req.NotesAfter)
		if err != nil {
			return uuid.Nil, err
		}

		newFanfic.FirstChapter = &spec.NewChapter{
			AuthorID:        userID,
			Title:           strings.TrimSpace(req.ChapterTitle),
			Body:            body,
			Images:          pictures.Kept,
			WaitingPictures: pictures.Waiting,
			NotesBefore:     before,
			NotesAfter:      after,
			WordCount:       countWords(body),
		}
	}

	created, saved, err := s.fanficRepo.CreateWithDetails(ctx, newFanfic)
	if errors.Is(err, daoerr.ErrNotFound) {
		return uuid.Nil, ErrUnknownCategory
	}
	if errors.Is(err, daoerr.ErrConflict) {
		return uuid.Nil, category.ErrAlreadyExists
	}
	if err != nil {
		return uuid.Nil, err
	}

	s.announceNewCharacters(ctx, userID, categoryRows, relations.Characters, saved.Characters)

	added, err := s.inspirationRepo.Replace(ctx, spec.FanficInspirations{FanficID: created, InspiredByIDs: inspirations})
	if err != nil {
		return uuid.Nil, err
	}

	if fields.Status != model.FanficStatusDraft {
		s.mentionSvc.NotifyAsync(ctx, notification.Reference{Kind: notification.KindFanfic, EntityID: created}, userID, fields.Summary+"\n"+body)
		story := subscription.StoryRef{ID: created, AuthorID: userID, Title: fields.Title}
		s.subscriptions.StoryPosted(ctx, story, saved)
		go s.notifyInspired(context.WithoutCancel(ctx), story, added)
	}

	return created, nil
}

func (s *service) canEditAny(ctx context.Context, viewerID uuid.UUID) bool {
	return viewerID != uuid.Nil && s.authz.Can(ctx, viewerID, authz.PermEditAnyFanfic)
}

func (s *service) readable(ctx context.Context, authorID uuid.UUID, status, visibility string, viewerID uuid.UUID) bool {
	if authorID == viewerID {
		return true
	}

	if status == model.FanficStatusDraft {
		return s.canEditAny(ctx, viewerID)
	}

	if visibility != DefaultVisibility && viewerID == uuid.Nil {
		return false
	}

	return true
}

func (s *service) CanSeeUpload(ctx context.Context, key string, viewerID uuid.UUID) (bool, error) {
	if strings.HasPrefix(key, storyImageSubDir+"/") {
		return s.canSeeStoryImage(ctx, upload.URLForKey(key), viewerID)
	}

	if !strings.HasPrefix(key, coverSubDir+"/") {
		return true, nil
	}

	found, err := s.fanficRepo.GetUploadFanficID(ctx, upload.URLForKey(key))
	if errors.Is(err, daoerr.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return s.readable(ctx, found.AuthorID, found.Status, found.Visibility, viewerID), nil
}

func (s *service) canSeeStoryImage(ctx context.Context, url string, viewerID uuid.UUID) (bool, error) {
	uses, err := s.fanficRepo.ListImageUses(ctx, url)
	if err != nil {
		return false, err
	}

	for _, use := range uses {
		if use.Unused && use.AuthorID == viewerID {
			return true, nil
		}

		if !use.Unused && s.readable(ctx, use.AuthorID, use.Status, use.Visibility, viewerID) {
			return true, nil
		}
	}

	return false, nil
}

func (s *service) UploadStoryImage(ctx context.Context, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	urlPath, err := s.uploadSvc.SaveImage(ctx, storyImageSubDir, uuid.New(), fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}

	if err := s.fanficRepo.AddUnusedImage(ctx, spec.FanficImageUpload{URL: urlPath, UserID: userID}); err != nil {
		s.uploadSvc.Delete(urlPath)

		return "", err
	}

	return urlPath, nil
}

func (s *service) KeptStoryImages(ctx context.Context, userID uuid.UUID, urls []string) ([]string, error) {
	if len(urls) == 0 {
		return []string{}, nil
	}

	kept, err := s.fanficRepo.ListOwnedImages(ctx, spec.ImageOwnership{OwnerIDs: []uuid.UUID{userID}, URLs: urls})
	if err != nil {
		return nil, err
	}

	if kept == nil {
		return []string{}, nil
	}

	return kept, nil
}

func (s *service) ExpireUnusedImages(ctx context.Context) (int, error) {
	expired, err := s.fanficRepo.ExpireUnusedImages(ctx, time.Now().Add(-unusedImageLifetime))
	if err != nil {
		return 0, err
	}

	s.uploadSvc.Delete(expired...)

	return len(expired), nil
}

func (s *service) loadReadable(ctx context.Context, id, viewerID uuid.UUID) (*model.Fanfic, error) {
	row, err := s.fanficRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if row == nil || !s.readable(ctx, row.Author.ID, row.Status, row.Visibility, viewerID) {
		return nil, ErrNotFound
	}

	return row, nil
}

func (s *service) GetFanfic(ctx context.Context, id uuid.UUID, viewer Viewer) (*dto.FanficDetailResponse, error) {
	row, err := s.loadReadable(ctx, id, viewer.ID)
	if err != nil {
		return nil, err
	}

	if row.Status != model.FanficStatusDraft && viewer.Identity != "" {
		if s.recordView(ctx, id, viewer.Identity) {
			row.ViewCount++
		}
	}

	chapters := make([]dto.FanficChapterSummary, len(row.Chapters))
	for i, ch := range row.Chapters {
		chapters[i] = ch.ToResponse()
	}

	viewerBlocked := false
	reading := model.ReadingProgress{}
	if viewer.ID != uuid.Nil {
		viewerBlocked, err = s.blockSvc.IsBlockedEither(ctx, viewer.ID, row.Author.ID)
		if err != nil {
			return nil, fmt.Errorf("block check: %w", err)
		}

		saved, err := s.fanficRepo.GetReadingProgress(ctx, spec.FanficUserRef{UserID: viewer.ID, FanficID: id})
		if err != nil {
			return nil, fmt.Errorf("reading progress: %w", err)
		}
		if saved != nil {
			reading = *saved
		}
	}

	memberships, err := s.seriesRepo.ListForFanfic(ctx, spec.FanficSeriesLookup{FanficID: id, ViewerID: viewer.ID, SignedIn: viewer.ID != uuid.Nil})
	if err != nil {
		return nil, fmt.Errorf("fanfic series: %w", err)
	}

	series := make([]dto.FanficSeriesResponse, 0, len(memberships))
	for _, membership := range memberships {
		series = append(series, dto.FanficSeriesResponse{
			ID:        membership.SeriesID,
			Title:     membership.Title,
			Position:  membership.Position,
			PartCount: membership.PartCount,
		})
	}

	detail := &dto.FanficDetailResponse{
		FanficResponse:  row.ToResponse(row.Relations),
		Notes:           row.Notes,
		AllowDownload:   row.AllowDownload,
		AllowKudos:      row.AllowKudos,
		Chapters:        chapters,
		ReadingProgress: reading.ChapterNumber,
		ReadThrough:     reading.ReadThrough,
		ViewerBlocked:   viewerBlocked,
		Series:          series,
		CanEdit:         viewer.ID != uuid.Nil && (row.Author.ID == viewer.ID || s.canEditAny(ctx, viewer.ID)),
		CanAddChapter:   viewer.ID != uuid.Nil && row.Author.ID == viewer.ID,
	}

	if err := s.fillInspirations(ctx, detail, viewer.ID); err != nil {
		return nil, err
	}

	if viewer.ID != uuid.Nil {
		if err := s.fillViewerState(ctx, detail, viewer.ID); err != nil {
			return nil, err
		}
	}

	return detail, nil
}

func (s *service) fillInspirations(ctx context.Context, detail *dto.FanficDetailResponse, viewerID uuid.UUID) error {
	links, err := s.inspirationRepo.ListLinks(ctx, detail.ID)
	if err != nil {
		return fmt.Errorf("fanfic inspirations: %w", err)
	}

	inspiredBy := []dto.InspirationResponse{}
	for _, link := range links {
		visible := link.Author.ID == viewerID ||
			(link.Status != model.FanficStatusDraft && (link.Visibility == DefaultVisibility || viewerID != uuid.Nil))
		if !visible {
			continue
		}

		inspiredBy = append(inspiredBy, link.ToResponse())
	}

	detail.InspiredBy = inspiredBy

	return nil
}

func (s *service) ListInspired(ctx context.Context, id, viewerID uuid.UUID, page bounds.Page) (*dto.InspirationListResponse, error) {
	if _, err := s.loadReadable(ctx, id, viewerID); err != nil {
		return nil, err
	}

	listing := spec.InspiredStoryPage{FanficID: id, ViewerID: viewerID, SignedIn: viewerID != uuid.Nil, Limit: page.Limit(), Offset: page.Offset()}

	links, err := s.inspirationRepo.ListInspired(ctx, listing)
	if err != nil {
		return nil, err
	}

	total, err := s.inspirationRepo.CountInspired(ctx, listing)
	if err != nil {
		return nil, err
	}

	stories := make([]dto.InspirationResponse, 0, len(links))
	for _, link := range links {
		stories = append(stories, link.ToResponse())
	}

	return &dto.InspirationListResponse{Stories: stories, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) fillViewerState(ctx context.Context, detail *dto.FanficDetailResponse, viewerID uuid.UUID) error {
	ref := spec.FanficUserRef{UserID: viewerID, FanficID: detail.ID}

	kudos, err := s.kudosRepo.Has(ctx, ref)
	if err != nil {
		return err
	}

	subscribed, err := s.subscriptions.IsSubscribed(ctx, viewerID, spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: detail.ID})
	if err != nil {
		return err
	}

	bookmark, err := s.bookmarkRepo.Get(ctx, ref)
	if err != nil && !errors.Is(err, daoerr.ErrNotFound) {
		return err
	}

	detail.ViewerKudos = kudos
	detail.ViewerSubscribed = subscribed
	if bookmark != nil {
		response := bookmark.ToResponse()
		detail.ViewerBookmark = &response
	}

	return nil
}

func (s *service) recordView(ctx context.Context, id uuid.UUID, identity string) bool {
	viewerHash, err := s.viewHasher.Hash(ctx, identity)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("fanfic_id", id.String()).Msg("view not counted, no view hash key")

		return false
	}

	isNew, err := s.fanficRepo.RecordView(ctx, spec.ViewRecord{TargetID: id, ViewerHash: viewerHash})
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("fanfic_id", id.String()).Msg("record fanfic view failed")

		return false
	}

	return isNew
}

func (s *service) authorise(ctx context.Context, id, userID uuid.UUID, perm authz.Permission) (*model.Fanfic, error) {
	story, err := s.fanficRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if story == nil {
		return nil, ErrNotFound
	}

	if story.Author.ID != userID && !s.authz.Can(ctx, userID, perm) {
		return nil, ErrNotAuthor
	}

	return story, nil
}

func (s *service) UpdateFanfic(ctx context.Context, id, userID uuid.UUID, req dto.UpdateFanficRequest) error {
	before, err := s.authorise(ctx, id, userID, authz.PermEditAnyFanfic)
	if err != nil {
		return err
	}

	authorID := before.Author.ID
	asAdmin := authorID != userID

	if strings.TrimSpace(req.Status) == "" {
		req.Status = before.Status
	}

	fields, err := s.validateFields(ctx, spec.FanficFields{
		Title:         req.Title,
		Summary:       req.Summary,
		Notes:         req.Notes,
		Rating:        req.Rating,
		Language:      req.Language,
		Status:        req.Status,
		IsOneshot:     req.IsOneshot,
		Visibility:    req.Visibility,
		AllowDownload: req.AllowDownload,
	})
	if err != nil {
		return err
	}

	if asAdmin {
		fields.AllowDownload = before.AllowDownload
	}

	relations, categoryRows, err := s.relations(ctx, authorID, keptFrom(before.Relations), req.Warnings, req.Genres, req.Tags, req.CategoryIDs, req.NewFandoms, req.Characters, req.Pairings)
	if err != nil {
		return err
	}

	inspirations, err := s.checkInspirations(ctx, id, authorID, req.InspiredByIDs)
	if err != nil {
		return err
	}

	update := spec.FanficUpdate{ID: id, UserID: userID, AsAdmin: asAdmin, FanficFields: fields, Relations: relations}

	firstPublished, saved, err := s.fanficRepo.UpdateWithDetails(ctx, update)
	if errors.Is(err, daoerr.ErrNotFound) {
		return ErrUnknownCategory
	}
	if errors.Is(err, daoerr.ErrConflict) {
		return category.ErrAlreadyExists
	}
	if err != nil {
		return err
	}

	s.announceNewCharacters(ctx, authorID, categoryRows, relations.Characters, saved.Characters)

	added, err := s.inspirationRepo.Replace(ctx, spec.FanficInspirations{FanficID: id, InspiredByIDs: inspirations})
	if err != nil {
		return err
	}

	story := subscription.StoryRef{ID: id, AuthorID: authorID, Title: fields.Title}
	switch {
	case firstPublished:
		go s.notifyInspired(context.WithoutCancel(ctx), story, inspirations)
	case fields.Status != model.FanficStatusDraft:
		go s.notifyInspired(context.WithoutCancel(ctx), story, added)
		s.subscriptions.StoryChanged(ctx, story, relationsBefore(before.Relations), saved)
	}

	if asAdmin {
		s.writeAudit(ctx, audit.NewEntry{
			ActorID:    userID,
			Action:     audit.ActionFanficUpdateAdmin,
			TargetType: audit.TargetFanfic,
			TargetID:   id.String(),
			Details:    fanficUpdateDetails(before, update),
			SubjectID:  authorID,
		})
	}

	if firstPublished {
		firstChapterBody, err := s.firstChapterBody(ctx, id)
		if err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("fanfic_id", id.String()).Msg("first chapter not scanned for mentions")
		}

		s.mentionSvc.NotifyAsync(ctx, notification.Reference{Kind: notification.KindFanfic, EntityID: id}, authorID, fields.Summary+"\n"+firstChapterBody)
		s.subscriptions.StoryPosted(ctx, story, saved)
	}

	return nil
}

func relationsBefore(before model.FanficRelations) spec.FanficRelations {
	relations := spec.FanficRelations{
		CategoryIDs: make([]uuid.UUID, 0, len(before.Categories)),
		Characters:  make([]spec.FanficCharacterChoice, 0, len(before.Characters)),
	}

	for _, category := range before.Categories {
		relations.CategoryIDs = append(relations.CategoryIDs, category.ID)
	}

	at := make(map[uuid.UUID]int, len(before.Characters))
	for i, character := range before.Characters {
		at[character.ID] = i
		relations.Characters = append(relations.Characters, spec.FanficCharacterChoice{CharacterID: character.ID})
	}

	for _, pairing := range before.Pairings {
		members := make([]int, 0, len(pairing.CharacterIDs))
		for _, id := range pairing.CharacterIDs {
			if index, ok := at[id]; ok {
				members = append(members, index)
			}
		}

		relations.Pairings = append(relations.Pairings, spec.FanficPairingChoice{Kind: pairing.Kind, Side: pairing.Side, Members: members})
	}

	return relations
}

func keptFrom(before model.FanficRelations) keptChoices {
	kept := keptChoices{
		categories: make(map[uuid.UUID]bool, len(before.Categories)),
		characters: make(map[uuid.UUID]bool, len(before.Characters)),
	}

	for _, category := range before.Categories {
		kept.categories[category.ID] = true
	}

	for _, character := range before.Characters {
		kept.characters[character.ID] = true
	}

	return kept
}

func (s *service) checkInspirations(ctx context.Context, storyID, authorID uuid.UUID, raw []uuid.UUID) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(raw))
	for _, id := range raw {
		if id != storyID && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	if len(ids) > maxInspirations {
		return nil, ErrTooManyInspirations
	}

	for _, id := range ids {
		row, err := s.fanficRepo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}

		if row == nil || row.Status == model.FanficStatusDraft || !s.readable(ctx, row.Author.ID, row.Status, row.Visibility, authorID) {
			return nil, ErrUnknownInspiration
		}
	}

	return ids, nil
}

func (s *service) notifyInspired(ctx context.Context, story subscription.StoryRef, inspiredByIDs []uuid.UUID) {
	if len(inspiredByIDs) == 0 {
		return
	}

	author, err := s.userRepo.GetByID(ctx, story.AuthorID)
	if err != nil || author == nil {
		logger.Ctx(ctx).Warn().Err(err).Str("fanfic_id", story.ID.String()).Msg("inspiring authors were not told, the author could not be loaded")

		return
	}

	params := make([]dto.NotifyParams, 0, len(inspiredByIDs))
	for _, id := range inspiredByIDs {
		inspiring, err := s.fanficRepo.GetByID(ctx, id)
		if err != nil || inspiring == nil {
			continue
		}

		params = append(params, dto.NotifyParams{
			RecipientID:   inspiring.Author.ID,
			Type:          dto.NotifStoryInspired,
			ReferenceID:   story.ID,
			ReferenceType: "fanfic",
			ActorID:       story.AuthorID,
			Message:       inspiring.Title,
			EmailActor:    author.DisplayLabel(),
			EmailAction:   fmt.Sprintf("says %q inspired %s story", inspiring.Title, author.Possessive()),
			EmailTitle:    story.Title,
			EmailLink:     "/stories/" + story.ID.String(),
		})
	}

	s.notification.NotifyMany(ctx, params)
}

func (s *service) firstChapterBody(ctx context.Context, fanficID uuid.UUID) (string, error) {
	found, err := s.fanficRepo.GetChapter(ctx, spec.FanficChapterLookup{FanficID: fanficID, ChapterNum: 1})
	if err != nil {
		return "", fmt.Errorf("fanfic first chapter: %w", err)
	}
	if found == nil || found.Chapter == nil {
		return "", nil
	}

	return found.Chapter.Body, nil
}

func (s *service) StoryForDownload(ctx context.Context, id, viewerID uuid.UUID) (*model.FanficWhole, error) {
	whole, err := s.fanficRepo.LoadWhole(ctx, id)
	if err != nil {
		return nil, err
	}
	if whole == nil || !whole.AllowDownload || whole.Status == model.FanficStatusDraft || !s.readable(ctx, whole.Author.ID, whole.Status, whole.Visibility, viewerID) {
		return nil, ErrNotFound
	}

	return whole, nil
}

func (s *service) DeleteFanfic(ctx context.Context, id, userID uuid.UUID) error {
	story, err := s.authorise(ctx, id, userID, authz.PermDeleteAnyFanfic)
	if err != nil {
		return err
	}

	authorID := story.Author.ID
	asAdmin := authorID != userID

	paths, err := s.fanficRepo.DeleteFanfic(ctx, spec.FanficDelete{ID: id, UserID: userID, AsAdmin: asAdmin})
	if err != nil {
		return err
	}

	action := audit.ActionFanficDelete
	if asAdmin {
		action = audit.ActionFanficDeleteAdmin
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    userID,
		Action:     action,
		TargetType: audit.TargetFanfic,
		TargetID:   id.String(),
		SubjectID:  authorID,
	})

	s.uploadSvc.Delete(paths...)

	return nil
}

func (s *service) listFilter(ctx context.Context, viewerID uuid.UUID, params fanficparams.ListParams) (spec.FanficListFilter, error) {
	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, viewerID)
	if err != nil {
		return spec.FanficListFilter{}, fmt.Errorf("blocked users: %w", err)
	}

	minWords, maxWords := params.WordRange()

	filter := spec.FanficListFilter{
		ViewerID:       viewerID,
		SignedIn:       viewerID != uuid.Nil,
		CategoryID:     params.CategoryID,
		NoFandom:       params.NoFandom,
		Ratings:        params.Ratings(),
		Language:       params.Language,
		Status:         params.StatusFilter(),
		GenreA:         params.GenreA,
		GenreB:         params.GenreB,
		WithoutGenre:   params.WithoutGenre,
		Tag:            strings.TrimSpace(params.Tag),
		Characters:     params.Characters,
		Pairing:        params.Pairing,
		PairingKind:    params.PairingKindFilter(),
		MainPairing:    params.MainPairing,
		WithoutChars:   params.WithoutCharacters,
		WithoutPairing: params.WithoutPairing,
		MinWords:       minWords,
		MaxWords:       maxWords,
		UpdatedSince:   params.UpdatedSince(s.now()),
		Search:         params.Search,
		Sort:           params.Sort,
		Ascending:      params.Ascending,
		WithFacets:     params.WithFacets,
		ExcludeUserIDs: blockedIDs,
		Limit:          params.Limit,
		Offset:         params.Offset,
	}

	return filter, nil
}

func (s *service) ListFanfics(ctx context.Context, viewerID uuid.UUID, params fanficparams.ListParams) (*dto.FanficListResponse, error) {
	filter, err := s.listFilter(ctx, viewerID, params)
	if err != nil {
		return nil, err
	}

	capped := false
	if query := strings.TrimSpace(params.Query); query != "" {
		filter.IDs, capped, err = s.matchingStoryIDs(ctx, query, filter)
		if err != nil {
			return nil, err
		}
		if len(filter.IDs) == 0 {
			return emptyFanficList(params), nil
		}
	}

	filter.CountCap = storySearchLimit

	rows, total, facets, err := s.fanficRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	if total > storySearchLimit {
		total = storySearchLimit
		capped = true
	}

	list, err := s.buildFanficList(ctx, rows, total, params.Limit, params.Offset)
	if err != nil {
		return nil, err
	}
	list.TotalCapped = capped

	if params.WithFacets {
		list.Facets = emptyFacets()
		if facets != nil {
			list.Facets = facets.ToResponse()
		}
	}

	if params.WithHidden {
		hidden, err := s.hiddenCount(ctx, filter, params.Rating)
		if err != nil {
			return nil, err
		}

		list.HiddenCount = min(hidden, storySearchLimit)
		list.HiddenCapped = hidden > storySearchLimit
	}

	return list, nil
}

func onlyRatingFiltered(f spec.FanficListFilter) bool {
	noCharacters := !slices.ContainsFunc(f.Characters[:], func(id *uuid.UUID) bool { return id != nil }) &&
		!slices.ContainsFunc(f.WithoutChars[:], func(id *uuid.UUID) bool { return id != nil })

	return f.CategoryID != nil && noCharacters && f.Language == "" && f.Status == "" && f.GenreA == "" && f.GenreB == "" &&
		f.WithoutGenre == "" && f.Tag == "" && f.MinWords == 0 && f.MaxWords == 0 && f.UpdatedSince == nil &&
		f.Search == "" && len(f.IDs) == 0 && len(f.ExcludeUserIDs) == 0
}

func (s *service) hiddenCount(ctx context.Context, filter spec.FanficListFilter, rating string) (int, error) {
	hidesMature := false
	if filter.SignedIn {
		reader, err := s.userRepo.GetByID(ctx, filter.ViewerID)
		if err != nil {
			return 0, err
		}
		hidesMature = reader != nil && reader.HideMature
	}

	if rating == fanficparams.RatingAll && !hidesMature {
		return 0, nil
	}

	if rating != fanficparams.RatingGeneralTeen || !onlyRatingFiltered(filter) {
		return s.fanficRepo.CountHidden(ctx, filter)
	}

	counts, err := s.categoryRepo.GetStoryCounts(ctx, *filter.CategoryID)
	if err != nil {
		return 0, err
	}
	if counts == nil {
		return 0, nil
	}

	if filter.SignedIn {
		return counts.MatureStories + counts.NotRatedStories, nil
	}

	return counts.MaturePublicStories + counts.NotRatedPublicStories, nil
}

func (s *service) matchingStoryIDs(ctx context.Context, query string, filter spec.FanficListFilter) ([]uuid.UUID, bool, error) {
	results, err := s.searchRepo.QuickSearch(ctx, spec.QuickSearchQuery{
		ViewerID:     filter.ViewerID,
		Language:     filter.Language,
		SignedIn:     filter.SignedIn,
		Adult:        true,
		Query:        query,
		Types:        []model.SearchEntityType{model.SearchEntityFanfic},
		PerTypeLimit: storySearchLimit + 1,
	})
	if err != nil {
		return nil, false, fmt.Errorf("search stories: %w", err)
	}

	capped := len(results) > storySearchLimit
	if capped {
		results = results[:storySearchLimit]
	}

	ids := make([]uuid.UUID, 0, len(results))
	for _, result := range results {
		id, err := uuid.Parse(result.ID)
		if err != nil {
			return nil, false, fmt.Errorf("search result id: %w", err)
		}
		ids = append(ids, id)
	}

	return ids, capped, nil
}

func emptyFanficList(params fanficparams.ListParams) *dto.FanficListResponse {
	list := &dto.FanficListResponse{Fanfics: []dto.FanficResponse{}, Limit: params.Limit, Offset: params.Offset}
	if params.WithFacets {
		list.Facets = emptyFacets()
	}

	return list
}

func emptyFacets() *dto.FanficFacets {
	return &dto.FanficFacets{
		Language:      map[string]int{},
		Rating:        map[string]int{},
		Status:        map[string]int{},
		Genre:         map[string]int{},
		Category:      map[string]int{},
		CategoryNames: map[string]string{},
		Length:        map[string]int{},
	}
}

func (s *service) ListFanficsByAuthor(ctx context.Context, authorID, viewerID uuid.UUID, search string, page bounds.Page) (*dto.FanficListResponse, error) {
	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, viewerID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	rows, total, _, err := s.fanficRepo.List(ctx, spec.FanficListFilter{
		ViewerID:         viewerID,
		SignedIn:         viewerID != uuid.Nil,
		IncludeOwnDrafts: authorID == viewerID,
		AuthorID:         &authorID,
		Search:           search,
		Ratings:          fanficparams.ListParams{Rating: "all"}.Ratings(),
		Sort:             fanficparams.SortUpdated,
		ExcludeUserIDs:   blockedIDs,
		Limit:            page.Limit(),
		Offset:           page.Offset(),
	})
	if err != nil {
		return nil, err
	}

	return s.buildFanficList(ctx, rows, total, page.Limit(), page.Offset())
}

func (s *service) ListReading(ctx context.Context, userID uuid.UUID) (*dto.ReadingListResponse, error) {
	progress, err := s.fanficRepo.ListReadingProgress(ctx, spec.ReadingProgressList{UserID: userID, Limit: readingListLimit})
	if err != nil {
		return nil, err
	}

	result := &dto.ReadingListResponse{Items: []dto.ReadingItemResponse{}}
	if len(progress) == 0 {
		return result, nil
	}

	ids := make([]uuid.UUID, len(progress))
	for i, row := range progress {
		ids[i] = row.FanficID
	}

	fanfics, err := s.ListFanficsByIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]dto.FanficResponse, len(fanfics))
	for _, fanfic := range fanfics {
		byID[fanfic.ID] = fanfic
	}

	for _, row := range progress {
		fanfic, ok := byID[row.FanficID]
		if !ok {
			continue
		}

		result.Items = append(result.Items, dto.ReadingItemResponse{Fanfic: fanfic, ChapterNumber: row.ChapterNumber, ReadThrough: row.ReadThrough, UpdatedAt: row.UpdatedAt})
	}

	return result, nil
}

func (s *service) ListReadingShelf(ctx context.Context, userID uuid.UUID, finished bool, search string, page bounds.Page) (*dto.FanficListResponse, error) {
	shelf, total, err := s.fanficRepo.ListReadingShelf(ctx, spec.ReadingShelfPage{
		UserID:   userID,
		Finished: finished,
		Search:   search,
		Limit:    page.Limit(),
		Offset:   page.Offset(),
	})
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(shelf))
	for _, entry := range shelf {
		ids = append(ids, entry.FanficID)
	}

	fanfics, err := s.ListFanficsByIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}

	return &dto.FanficListResponse{Fanfics: fanfics, Total: total, Limit: page.Limit(), Offset: page.Offset()}, nil
}

func (s *service) ListFanficsByIDs(ctx context.Context, viewerID uuid.UUID, ids []uuid.UUID) ([]dto.FanficResponse, error) {
	if len(ids) == 0 {
		return []dto.FanficResponse{}, nil
	}

	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, viewerID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	rows, _, _, err := s.fanficRepo.List(ctx, spec.FanficListFilter{
		ViewerID:         viewerID,
		SignedIn:         viewerID != uuid.Nil,
		IncludeOwnDrafts: true,
		Ratings:          fanficparams.ListParams{Rating: "all"}.Ratings(),
		Sort:             fanficparams.SortUpdated,
		ExcludeUserIDs:   blockedIDs,
		IDs:              ids,
		Limit:            len(ids),
	})
	if err != nil {
		return nil, err
	}

	list, err := s.buildFanficList(ctx, rows, len(rows), len(ids), 0)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]dto.FanficResponse, len(list.Fanfics))
	for _, fanfic := range list.Fanfics {
		byID[fanfic.ID] = fanfic
	}

	ordered := make([]dto.FanficResponse, 0, len(ids))
	for _, id := range ids {
		if fanfic, ok := byID[id]; ok {
			ordered = append(ordered, fanfic)
		}
	}

	return ordered, nil
}

func (s *service) buildFanficList(ctx context.Context, rows []model.FanficSummary, total, limit, offset int) (*dto.FanficListResponse, error) {
	fanficIDs := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		fanficIDs[i] = r.ID
	}

	batch, err := s.fanficRepo.GetRelationsBatch(ctx, fanficIDs)
	if err != nil {
		return nil, fmt.Errorf("fanfic relations: %w", err)
	}

	fanfics := make([]dto.FanficResponse, len(rows))
	for i, r := range rows {
		fanfics[i] = r.ToResponse(batch.For(r.ID))
	}

	return &dto.FanficListResponse{
		Fanfics: fanfics,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
	}, nil
}

func (s *service) UploadCoverImage(ctx context.Context, fanficID, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	if _, err := s.authorise(ctx, fanficID, userID, authz.PermEditAnyFanfic); err != nil {
		return "", err
	}

	previous, err := s.fanficRepo.GetCoverImagePaths(ctx, fanficID)
	if err != nil {
		return "", err
	}

	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	urlPath, err := s.uploadSvc.SaveImage(ctx, coverSubDir, uuid.New(), fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}

	if err := s.fanficRepo.UpdateCoverImage(ctx, spec.FanficCoverUpdate{ID: fanficID, ImageURL: urlPath}); err != nil {
		s.uploadSvc.Delete(urlPath)

		return "", err
	}

	s.uploadSvc.Delete(previous...)

	return urlPath, nil
}

func (s *service) RemoveCoverImage(ctx context.Context, fanficID, userID uuid.UUID) error {
	if _, err := s.authorise(ctx, fanficID, userID, authz.PermEditAnyFanfic); err != nil {
		return err
	}

	previous, err := s.fanficRepo.GetCoverImagePaths(ctx, fanficID)
	if err != nil {
		return err
	}

	if err := s.fanficRepo.UpdateCoverImage(ctx, spec.FanficCoverUpdate{ID: fanficID}); err != nil {
		return err
	}

	s.uploadSvc.Delete(previous...)

	return nil
}

func (s *service) CreateChapter(ctx context.Context, fanficID, userID uuid.UUID, req dto.CreateChapterRequest) (uuid.UUID, error) {
	story, err := s.fanficRepo.GetByID(ctx, fanficID)
	if err != nil {
		return uuid.Nil, err
	}
	if story == nil {
		return uuid.Nil, ErrNotFound
	}
	if story.Author.ID != userID {
		return uuid.Nil, ErrNotAuthor
	}

	body, pictures, err := sanitiseBody(req.Body)
	if err != nil {
		return uuid.Nil, err
	}
	if body == "" {
		return uuid.Nil, ErrEmptyBody
	}

	body, pictures, err = s.ownPicturesOnly(ctx, body, pictures, story.Author.ID)
	if err != nil {
		return uuid.Nil, err
	}

	before, after, err := checkChapterNotes(req.NotesBefore, req.NotesAfter)
	if err != nil {
		return uuid.Nil, err
	}

	chapterID, err := s.fanficRepo.CreateChapterWithCount(ctx, spec.NewChapter{
		FanficID:        fanficID,
		AuthorID:        story.Author.ID,
		Title:           strings.TrimSpace(req.Title),
		Body:            body,
		Images:          pictures.Kept,
		WaitingPictures: pictures.Waiting,
		NotesBefore:     before,
		NotesAfter:      after,
		WordCount:       countWords(body),
	})
	if err != nil {
		return uuid.Nil, err
	}

	if story.Status != model.FanficStatusDraft {
		ref, err := s.fanficRepo.GetChapterRef(ctx, chapterID)
		if err != nil {
			logger.Ctx(ctx).Error().Err(err).Str("chapter_id", chapterID.String()).Msg("new chapter could not be placed, subscribers were not told about it")

			return chapterID, nil
		}

		s.subscriptions.ChapterPosted(ctx, subscription.StoryRef{ID: fanficID, AuthorID: story.Author.ID, Title: story.Title}, chapterID, ref.ChapterNum)
	}

	return chapterID, nil
}

func (s *service) GiveKudos(ctx context.Context, fanficID, userID uuid.UUID) error {
	story, err := s.loadReadable(ctx, fanficID, userID)
	if err != nil {
		return err
	}

	if story.Author.ID == userID {
		return ErrOwnStoryKudos
	}

	if !story.AllowKudos {
		return ErrKudosOff
	}

	if story.Status == model.FanficStatusDraft {
		return ErrNotFound
	}

	blocked, err := s.blockSvc.IsBlockedEither(ctx, userID, story.Author.ID)
	if err != nil {
		return fmt.Errorf("block check: %w", err)
	}

	if blocked {
		return block.ErrUserBlocked
	}

	_, err = s.kudosRepo.Add(ctx, spec.FanficUserRef{UserID: userID, FanficID: fanficID})

	return err
}

func (s *service) TakeBackKudos(ctx context.Context, fanficID, userID uuid.UUID) error {
	_, err := s.kudosRepo.Remove(ctx, spec.FanficUserRef{UserID: userID, FanficID: fanficID})

	return err
}

func (s *service) GetChapter(ctx context.Context, fanficID uuid.UUID, chapterNumber int, viewerID uuid.UUID) (*dto.FanficChapterResponse, error) {
	if chapterNumber < 1 {
		return nil, ErrInvalidChapterPage
	}

	found, err := s.fanficRepo.GetChapter(ctx, spec.FanficChapterLookup{FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return nil, err
	}
	if found == nil || !s.readable(ctx, found.AuthorID, found.Status, found.Visibility, viewerID) {
		return nil, ErrNotFound
	}
	if found.Chapter == nil {
		return nil, ErrChapterNotFound
	}

	ch := found.Chapter

	return &dto.FanficChapterResponse{
		ID:          ch.ID,
		ChapterNum:  ch.ChapterNum,
		Title:       ch.Title,
		Body:        ch.Body,
		NotesBefore: ch.NotesBefore,
		NotesAfter:  ch.NotesAfter,
		WordCount:   ch.WordCount,
		HasPrev:     chapterNumber > 1,
		HasNext:     chapterNumber < found.ChapterCount,
		CreatedAt:   ch.CreatedAt,
		UpdatedAt:   ch.UpdatedAt,
	}, nil
}

func (s *service) readableChapterNumber(ctx context.Context, fanficID uuid.UUID, chapterNumber int, viewerID uuid.UUID) error {
	if chapterNumber < 1 {
		return ErrInvalidChapterPage
	}

	found, err := s.fanficRepo.GetChapter(ctx, spec.FanficChapterLookup{FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return err
	}
	if found == nil || !s.readable(ctx, found.AuthorID, found.Status, found.Visibility, viewerID) {
		return ErrNotFound
	}
	if found.Chapter == nil {
		return ErrChapterNotFound
	}

	return nil
}

func (s *service) RecordReading(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error) {
	if err := s.readableChapterNumber(ctx, fanficID, chapterNumber, userID); err != nil {
		return nil, err
	}

	saved, err := s.fanficRepo.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: userID, FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return nil, err
	}

	state := saved.ToResponse()

	return &state, nil
}

func (s *service) MarkRead(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error) {
	if err := s.readableChapterNumber(ctx, fanficID, chapterNumber, userID); err != nil {
		return nil, err
	}

	saved, err := s.fanficRepo.MarkReadThrough(ctx, spec.FanficReadingProgress{UserID: userID, FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return nil, err
	}

	state := saved.ToResponse()

	return &state, nil
}

func (s *service) MarkUnread(ctx context.Context, fanficID, userID uuid.UUID, chapterNumber int) (*dto.ReadingStateResponse, error) {
	if err := s.readableChapterNumber(ctx, fanficID, chapterNumber, userID); err != nil {
		return nil, err
	}

	saved, err := s.fanficRepo.MarkUnreadFrom(ctx, spec.FanficReadingProgress{UserID: userID, FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return nil, err
	}

	state := dto.ReadingStateResponse{}
	if saved != nil {
		state = saved.ToResponse()
	}

	return &state, nil
}

func (s *service) ForgetReading(ctx context.Context, fanficID, userID uuid.UUID) error {
	return s.fanficRepo.DeleteReadingProgress(ctx, spec.FanficUserRef{UserID: userID, FanficID: fanficID})
}

func (s *service) chapterAuthor(ctx context.Context, chapterID, userID uuid.UUID, perm authz.Permission) (*model.ChapterRef, error) {
	ref, err := s.fanficRepo.GetChapterRef(ctx, chapterID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrChapterNotFound
	}
	if err != nil {
		return nil, err
	}

	if ref.AuthorID != userID && !s.authz.Can(ctx, userID, perm) {
		return nil, ErrNotAuthor
	}

	return ref, nil
}

func (s *service) UpdateChapter(ctx context.Context, chapterID, userID uuid.UUID, req dto.UpdateChapterRequest) error {
	ref, err := s.chapterAuthor(ctx, chapterID, userID, authz.PermEditAnyFanfic)
	if err != nil {
		return err
	}

	asAdmin := ref.AuthorID != userID

	body, pictures, err := sanitiseBody(req.Body)
	if err != nil {
		return err
	}
	if body == "" {
		return ErrEmptyBody
	}

	body, pictures, err = s.ownPicturesOnly(ctx, body, pictures, ref.AuthorID, userID)
	if err != nil {
		return err
	}

	before, after, err := checkChapterNotes(req.NotesBefore, req.NotesAfter)
	if err != nil {
		return err
	}

	chapterUpdate := spec.ChapterUpdate{
		ID:              chapterID,
		FanficID:        ref.FanficID,
		AuthorID:        ref.AuthorID,
		EditorID:        userID,
		Title:           strings.TrimSpace(req.Title),
		Body:            body,
		Images:          pictures.Kept,
		WaitingPictures: pictures.Waiting,
		NotesBefore:     before,
		NotesAfter:      after,
		WordCount:       countWords(body),
	}

	removed, err := s.fanficRepo.UpdateChapterWithCount(ctx, chapterUpdate)
	if err != nil {
		return err
	}

	s.uploadSvc.Delete(removed...)

	if asAdmin {
		s.writeAudit(ctx, audit.NewEntry{
			ActorID:    userID,
			Action:     audit.ActionFanficChapterUpdateAdmin,
			TargetType: audit.TargetFanficChapter,
			TargetID:   chapterID.String(),
			Details:    fmt.Sprintf("title=%s,word_count=%d", chapterUpdate.Title, chapterUpdate.WordCount),
			SubjectID:  ref.AuthorID,
		})
	}

	return nil
}

func (s *service) DeleteChapter(ctx context.Context, chapterID, userID uuid.UUID) error {
	ref, err := s.chapterAuthor(ctx, chapterID, userID, authz.PermDeleteAnyFanfic)
	if err != nil {
		return err
	}

	pictures, err := s.fanficRepo.DeleteChapterWithCount(ctx, chapterID)
	if err != nil {
		return err
	}

	s.uploadSvc.Delete(pictures...)

	action := audit.ActionFanficChapterDelete
	if ref.AuthorID != userID {
		action = audit.ActionFanficChapterDeleteAdmin
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    userID,
		Action:     action,
		TargetType: audit.TargetFanficChapter,
		TargetID:   chapterID.String(),
		SubjectID:  ref.AuthorID,
	})

	return nil
}

func (s *service) GetLanguages(ctx context.Context) ([]dto.LanguageResponse, error) {
	rows, err := s.fanficRepo.GetLanguages(ctx)
	if err != nil {
		return nil, err
	}

	languages := make([]dto.LanguageResponse, 0, len(rows))
	for _, row := range rows {
		languages = append(languages, dto.LanguageResponse{Code: row.Code, Name: row.Name})
	}

	return languages, nil
}

func (s *service) GetGenres(ctx context.Context) (*dto.GenreListResponse, error) {
	genres, err := s.fanficRepo.GetGenres(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.GenreListResponse{Genres: genres}, nil
}

func (s *service) SuggestTags(ctx context.Context, viewerID uuid.UUID, search string, page bounds.Page) (*dto.TagSuggestionListResponse, error) {
	search = strings.TrimSpace(search)
	if search == "" {
		return &dto.TagSuggestionListResponse{Tags: []dto.TagSuggestionResponse{}}, nil
	}

	uses, err := s.fanficRepo.SuggestTags(ctx, spec.TagSuggestionQuery{ViewerID: viewerID, Search: search, Limit: page.Limit()})
	if err != nil {
		return nil, err
	}

	tags := make([]dto.TagSuggestionResponse, 0, len(uses))
	for _, use := range uses {
		tags = append(tags, use.ToResponse())
	}

	return &dto.TagSuggestionListResponse{Tags: tags}, nil
}

func (s *service) AddGenre(ctx context.Context, actorID uuid.UUID, req dto.CreateGenreRequest) error {
	name := strings.Join(strings.Fields(req.Name), " ")
	if name == "" {
		return ErrEmptyGenre
	}
	if utf8.RuneCountInString(name) > maxGenreRunes {
		return ErrGenreTooLong
	}

	if err := s.fanficRepo.CreateGenre(ctx, name); err != nil {
		if errors.Is(err, daoerr.ErrConflict) {
			return ErrGenreExists
		}
		return err
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    actorID,
		Action:     audit.ActionGenreCreate,
		TargetType: audit.TargetGenre,
		TargetID:   name,
	})

	return nil
}

func (s *service) ListComments(ctx context.Context, fanficID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error) {
	if _, err := s.loadReadable(ctx, fanficID, viewerID); err != nil {
		return nil, err
	}

	return s.commentSvc.Thread(ctx, spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: fanficID}, viewerID, page)
}

func (s *service) ListCommentLikers(ctx context.Context, fanficID, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error) {
	if _, err := s.loadReadable(ctx, fanficID, viewerID); err != nil {
		return nil, err
	}

	return s.commentSvc.Likers(ctx, spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: fanficID}, commentID, viewerID, page)
}

func (s *service) CreateComment(ctx context.Context, fanficID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	fanfic, err := s.loadReadable(ctx, fanficID, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if fanfic.Status == model.FanficStatusDraft {
		return uuid.Nil, ErrNotFound
	}

	return s.commentSvc.Create(ctx, spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: fanficID}, userID, req, files)
}

func (s *service) readableChapter(ctx context.Context, chapterID, viewerID uuid.UUID) (*model.ChapterRef, error) {
	ref, err := s.fanficRepo.GetChapterRef(ctx, chapterID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrChapterNotFound
	}
	if err != nil {
		return nil, err
	}

	if !s.readable(ctx, ref.AuthorID, ref.Status, ref.Visibility, viewerID) {
		return nil, ErrNotFound
	}

	return ref, nil
}

func (s *service) ListChapterComments(ctx context.Context, chapterID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error) {
	if _, err := s.readableChapter(ctx, chapterID, viewerID); err != nil {
		return nil, err
	}

	return s.commentSvc.Thread(ctx, spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapterID}, viewerID, page)
}

func (s *service) ListChapterCommentLikers(ctx context.Context, chapterID, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error) {
	if _, err := s.readableChapter(ctx, chapterID, viewerID); err != nil {
		return nil, err
	}

	return s.commentSvc.Likers(ctx, spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapterID}, commentID, viewerID, page)
}

func (s *service) CreateChapterComment(ctx context.Context, chapterID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	ref, err := s.readableChapter(ctx, chapterID, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if ref.Status == model.FanficStatusDraft {
		return uuid.Nil, ErrNotFound
	}

	return s.commentSvc.Create(ctx, spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapterID}, userID, req, files)
}

func (s *service) GetChapterRef(ctx context.Context, chapterID, viewerID uuid.UUID) (*dto.ChapterRefResponse, error) {
	ref, err := s.readableChapter(ctx, chapterID, viewerID)
	if err != nil {
		return nil, err
	}

	return &dto.ChapterRefResponse{FanficID: ref.FanficID, ChapterNum: ref.ChapterNum}, nil
}

func (s *service) PruneViews(ctx context.Context) (int64, error) {
	return s.fanficRepo.DeleteViewsBefore(ctx, s.now().Add(-48*time.Hour))
}

func (s *service) CountViews(ctx context.Context) {
	for ctx.Err() == nil {
		n, err := s.countQueuedViews(ctx)
		if err != nil {
			logger.Ctx(ctx).Error().Err(err).Msg("count queued story hits failed")
		}
		if err == nil && n > 0 {
			continue
		}
	}
}

func (s *service) countQueuedViews(ctx context.Context) (int, error) {
	queued, popErr := s.cache.PopAll(ctx, cache.ViewQueue.Key())
	if len(queued) == 0 {
		return 0, popErr
	}

	errs := []error{popErr}
	views := map[uuid.UUID]int32{}
	for _, raw := range queued {
		id, err := uuid.Parse(raw)
		if err != nil {
			errs = append(errs, fmt.Errorf("queued view %q: %w", raw, err))
			continue
		}
		views[id]++
	}

	counts := spec.ViewCounts{}
	for id, count := range views {
		counts.FanficIDs = append(counts.FanficIDs, id)
		counts.Views = append(counts.Views, count)
	}

	if err := s.fanficRepo.SaveViewCounts(ctx, counts); err != nil {
		if requeueErr := s.cache.Push(ctx, cache.ViewQueue.Key(), queued...); requeueErr != nil {
			return 0, errors.Join(err, fmt.Errorf("put %d views back on the queue: %w", len(queued), requeueErr))
		}

		return 0, err
	}

	return len(queued), errors.Join(errs...)
}
