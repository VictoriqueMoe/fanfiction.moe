package fanfic

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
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
	"fanfiction.moe/internal/text"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/viewhash"

	"github.com/google/uuid"
)

const (
	defaultLanguage   = "en"
	defaultRating     = "not_rated"
	defaultVisibility = "public"
	maxFanficTagRunes = 30
	maxTags           = 10
	maxGenreRunes     = 30
	maxCategories     = 2
	maxCharacters     = 4
	maxInspirations   = 5
	maxTitleRunes     = 200
	maxSummaryRunes   = 1250
	maxNotesRunes     = 5000
	maxBodyBytes      = 2 << 20
	listSummaryRunes  = 200
	readingListLimit  = 12
	storySearchLimit  = 1000
	statusDraft       = "draft"
	statusInProgress  = "in_progress"
	statusComplete    = "complete"
	warningNoneApply  = "none_apply"
	warningNotChosen  = "choose_not_to_use"
	coverSubDir       = "fanfics"
)

var (
	validRatings = map[string]bool{
		"general": true, "teen": true, "mature": true, "explicit": true, "not_rated": true,
	}

	validWarnings = map[string]bool{
		warningNoneApply: true, warningNotChosen: true, "graphic_violence": true,
		"major_character_death": true, "non_con": true, "underage": true,
	}

	validVisibility = map[string]bool{
		"public": true, "registered": true,
	}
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
		StoryForDownload(ctx context.Context, id, viewerID uuid.UUID) (*dto.StoryDownload, error)
		CanSeeUpload(ctx context.Context, key string, viewerID uuid.UUID) (bool, error)
		BackupStories(ctx context.Context, authorID uuid.UUID) ([]dto.BackupStory, error)
		ListFanfics(ctx context.Context, viewerID uuid.UUID, params fanficparams.ListParams) (*dto.FanficListResponse, error)
		ListFanficsByAuthor(ctx context.Context, authorID, viewerID uuid.UUID, search string, page bounds.Page) (*dto.FanficListResponse, error)
		ListReading(ctx context.Context, userID uuid.UUID) (*dto.ReadingListResponse, error)
		ListFanficsByIDs(ctx context.Context, viewerID uuid.UUID, ids []uuid.UUID) ([]dto.FanficResponse, error)
		GiveKudos(ctx context.Context, fanficID, userID uuid.UUID) error
		TakeBackKudos(ctx context.Context, fanficID, userID uuid.UUID) error
		UploadCoverImage(ctx context.Context, fanficID, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		RemoveCoverImage(ctx context.Context, fanficID, userID uuid.UUID) error

		CreateChapter(ctx context.Context, fanficID, userID uuid.UUID, req dto.CreateChapterRequest) (uuid.UUID, error)
		GetChapter(ctx context.Context, fanficID uuid.UUID, chapterNumber int, viewerID uuid.UUID) (*dto.FanficChapterResponse, error)
		UpdateChapter(ctx context.Context, chapterID, userID uuid.UUID, req dto.UpdateChapterRequest) error
		DeleteChapter(ctx context.Context, chapterID, userID uuid.UUID) error

		GetLanguages(ctx context.Context) ([]dto.LanguageResponse, error)
		GetGenres(ctx context.Context) (*dto.GenreListResponse, error)
		AddGenre(ctx context.Context, actorID uuid.UUID, req dto.CreateGenreRequest) error

		ListComments(ctx context.Context, fanficID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		CreateComment(ctx context.Context, fanficID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
		ListChapterComments(ctx context.Context, chapterID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		CreateChapterComment(ctx context.Context, chapterID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
		GetChapterPlace(ctx context.Context, chapterID, viewerID uuid.UUID) (*dto.ChapterPlaceResponse, error)
		PruneViews(ctx context.Context) (int64, error)
	}

	service struct {
		fanficRepo      repository.FanficRepository
		searchRepo      repository.SearchRepository
		categoryRepo    repository.CategoryRepository
		characterRepo   repository.CharacterRepository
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
		now             func() time.Time
	}

	keptChoices struct {
		categories map[uuid.UUID]bool
		characters map[uuid.UUID]bool
	}
)

func NewService(
	fanficRepo repository.FanficRepository,
	searchRepo repository.SearchRepository,
	categoryRepo repository.CategoryRepository,
	characterRepo repository.CharacterRepository,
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
) Service {
	return &service{
		inspirationRepo: inspirationRepo,
		notification:    notificationSvc,
		kudosRepo:       kudosRepo,
		bookmarkRepo:    bookmarkRepo,
		seriesRepo:      seriesRepo,
		subscriptions:   subscriptions,
		fanficRepo:      fanficRepo,
		searchRepo:      searchRepo,
		categoryRepo:    categoryRepo,
		characterRepo:   characterRepo,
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
	return status == statusDraft || status == statusInProgress || status == statusComplete
}

func (s *service) validateFields(ctx context.Context, raw spec.FanficFields) (spec.FanficFields, error) {
	fields := raw
	fields.Title = strings.TrimSpace(raw.Title)
	fields.Summary = strings.TrimSpace(raw.Summary)
	fields.Notes = strings.TrimSpace(raw.Notes)

	if fields.Title == "" {
		return fields, ErrEmptyTitle
	}
	if utf8.RuneCountInString(fields.Title) > maxTitleRunes {
		return fields, ErrTitleTooLong
	}
	if utf8.RuneCountInString(fields.Summary) > maxSummaryRunes {
		return fields, ErrSummaryTooLong
	}
	if utf8.RuneCountInString(fields.Notes) > maxNotesRunes {
		return fields, ErrNotesTooLong
	}

	fields.Rating = strings.TrimSpace(raw.Rating)
	if fields.Rating == "" {
		fields.Rating = defaultRating
	}
	if !validRatings[fields.Rating] {
		return fields, ErrInvalidRating
	}

	fields.Visibility = strings.TrimSpace(raw.Visibility)
	if fields.Visibility == "" {
		fields.Visibility = defaultVisibility
	}
	if !validVisibility[fields.Visibility] {
		return fields, ErrInvalidVisibility
	}

	fields.Status = strings.TrimSpace(raw.Status)
	if !validStatus(fields.Status) {
		return fields, ErrInvalidStatus
	}

	fields.Language = strings.TrimSpace(raw.Language)
	if fields.Language == "" {
		fields.Language = defaultLanguage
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
		if !validWarnings[w] {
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
	if len(tags) > maxTags {
		return nil, ErrTooManyTags
	}

	for _, t := range tags {
		if utf8.RuneCountInString(t) > maxFanficTagRunes {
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

func (s *service) resolveCategories(ctx context.Context, authorID uuid.UUID, kept keptChoices, raw []uuid.UUID) ([]uuid.UUID, error) {
	if len(raw) == 0 {
		return nil, ErrCategoryRequired
	}

	ids := make([]uuid.UUID, 0, len(raw))
	for _, id := range raw {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) > maxCategories {
		return nil, ErrTooManyCategories
	}

	rows, err := s.categoryRepo.ListByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]model.Category, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}

	resolved := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		row, ok := byID[id]
		if !ok {
			return nil, ErrUnknownCategory
		}

		closed := row.Kind == model.CategoryKindUniverse && row.Universe != nil &&
			!row.Universe.IsOpen && row.Universe.Owner.ID != authorID
		if closed && !kept.categories[id] {
			return nil, ErrClosedUniverse
		}

		target := id
		if row.MergedInto != nil {
			target = *row.MergedInto
		}

		if !slices.Contains(resolved, target) {
			resolved = append(resolved, target)
		}
	}

	return resolved, nil
}

func (s *service) resolveCharacters(ctx context.Context, authorID uuid.UUID, kept keptChoices, categoryIDs []uuid.UUID, raw []dto.FanficCharacterChoice) ([]spec.FanficCharacterChoice, error) {
	if len(raw) > maxCharacters {
		return nil, ErrTooManyCharacters
	}
	if len(raw) == 0 {
		return nil, nil
	}

	ids := make([]uuid.UUID, 0, len(raw))
	for _, c := range raw {
		ids = append(ids, c.ID)
	}

	rows, err := s.characterRepo.ListByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]model.CharacterSummary, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}

	groups := map[int]int{}
	choices := make([]spec.FanficCharacterChoice, 0, len(raw))
	seen := map[uuid.UUID]bool{}
	for _, c := range raw {
		row, ok := byID[c.ID]
		if !ok {
			return nil, ErrUnknownCharacter
		}

		closed := row.IsOriginal && !row.IsOpen && row.Owner != nil && row.Owner.ID != authorID
		if closed && !kept.characters[row.ID] {
			return nil, ErrClosedCharacter
		}

		target := row.ID
		if row.MergedInto != nil {
			target = *row.MergedInto
		}

		if !slices.Contains(categoryIDs, row.CategoryID) && row.MergedInto == nil {
			return nil, ErrUnknownCharacter
		}

		if seen[target] {
			continue
		}
		seen[target] = true

		if c.PairingGroup != nil {
			if *c.PairingGroup != 0 && *c.PairingGroup != 1 {
				return nil, ErrInvalidPairing
			}
			groups[*c.PairingGroup]++
		}

		choices = append(choices, spec.FanficCharacterChoice{CharacterID: target, PairingGroup: c.PairingGroup})
	}

	for _, members := range groups {
		if members < 2 {
			return nil, ErrInvalidPairing
		}
	}

	return choices, nil
}

func (s *service) relations(ctx context.Context, authorID uuid.UUID, kept keptChoices, warnings, genres, tags []string, categoryIDs []uuid.UUID, characters []dto.FanficCharacterChoice) (spec.FanficRelations, error) {
	checkedWarnings, err := validateWarnings(warnings)
	if err != nil {
		return spec.FanficRelations{}, err
	}

	checkedGenres, err := s.validateGenres(ctx, genres)
	if err != nil {
		return spec.FanficRelations{}, err
	}

	checkedTags, err := s.validateTags(ctx, tags)
	if err != nil {
		return spec.FanficRelations{}, err
	}

	resolvedCategories, err := s.resolveCategories(ctx, authorID, kept, categoryIDs)
	if err != nil {
		return spec.FanficRelations{}, err
	}

	resolvedCharacters, err := s.resolveCharacters(ctx, authorID, kept, resolvedCategories, characters)
	if err != nil {
		return spec.FanficRelations{}, err
	}

	return spec.FanficRelations{
		Warnings:    checkedWarnings,
		Genres:      checkedGenres,
		Tags:        checkedTags,
		CategoryIDs: resolvedCategories,
		Characters:  resolvedCharacters,
	}, nil
}

func sanitiseBody(raw string) (string, error) {
	body := strings.TrimSpace(richtext.HTMLPolicy().Sanitize(raw))
	if len(body) > maxBodyBytes {
		return "", ErrBodyTooLong
	}

	return body, nil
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

	relations, err := s.relations(ctx, userID, keptChoices{}, req.Warnings, req.Genres, req.Tags, req.CategoryIDs, req.Characters)
	if err != nil {
		return uuid.Nil, err
	}

	inspirations, err := s.checkInspirations(ctx, uuid.Nil, userID, req.InspiredByIDs)
	if err != nil {
		return uuid.Nil, err
	}

	newFanfic := spec.NewFanfic{UserID: userID, FanficFields: fields, Relations: relations}

	body, err := sanitiseBody(req.Body)
	if err != nil {
		return uuid.Nil, err
	}
	if body != "" {
		newFanfic.FirstChapter = &spec.NewChapter{Title: strings.TrimSpace(req.ChapterTitle), Body: body, WordCount: countWords(body)}
	}

	created, err := s.fanficRepo.CreateWithDetails(ctx, newFanfic)
	if errors.Is(err, daoerr.ErrNotFound) {
		return uuid.Nil, ErrUnknownCategory
	}
	if err != nil {
		return uuid.Nil, err
	}

	added, err := s.inspirationRepo.Replace(ctx, spec.FanficInspirations{FanficID: created, InspiredByIDs: inspirations})
	if err != nil {
		return uuid.Nil, err
	}

	if fields.Status != statusDraft {
		s.mentionSvc.NotifyAsync(ctx, mention.Reference{Kind: mention.KindFanfic, EntityID: created}, userID, fields.Summary+"\n"+body)
		story := subscription.StoryRef{ID: created, AuthorID: userID, Title: fields.Title}
		s.subscriptions.StoryPosted(ctx, story, subscription.StoryPlaces{CategoryIDs: relations.CategoryIDs, Characters: relations.Characters})
		s.notifyInspired(ctx, story, added)
	}

	return created, nil
}

func (s *service) canEditAny(ctx context.Context, viewerID uuid.UUID) bool {
	return viewerID != uuid.Nil && s.authz.Can(ctx, viewerID, authz.PermEditAnyFanfic)
}

func (s *service) readable(ctx context.Context, row *model.Fanfic, viewerID uuid.UUID) bool {
	if row.Author.ID == viewerID {
		return true
	}

	if row.Status == statusDraft {
		return s.canEditAny(ctx, viewerID)
	}

	if row.Visibility != defaultVisibility && viewerID == uuid.Nil {
		return false
	}

	return true
}

func (s *service) CanSeeUpload(ctx context.Context, key string, viewerID uuid.UUID) (bool, error) {
	if !strings.HasPrefix(key, coverSubDir+"/") {
		return true, nil
	}

	id, err := s.fanficRepo.GetUploadFanficID(ctx, upload.URLForKey(key))
	if errors.Is(err, daoerr.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	row, err := s.fanficRepo.GetByID(ctx, id)
	if err != nil {
		return false, err
	}

	return row != nil && s.readable(ctx, row, viewerID), nil
}

func (s *service) loadReadable(ctx context.Context, id, viewerID uuid.UUID) (*model.Fanfic, error) {
	row, err := s.fanficRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if row == nil || !s.readable(ctx, row, viewerID) {
		return nil, ErrNotFound
	}

	return row, nil
}

func (s *service) GetFanfic(ctx context.Context, id uuid.UUID, viewer Viewer) (*dto.FanficDetailResponse, error) {
	row, err := s.loadReadable(ctx, id, viewer.ID)
	if err != nil {
		return nil, err
	}

	if row.Status != statusDraft && viewer.Identity != "" {
		if s.recordView(ctx, id, viewer.Identity) {
			row.ViewCount++
		}
	}

	batch, err := s.fanficRepo.GetRelationsBatch(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, fmt.Errorf("fanfic relations: %w", err)
	}

	chapterRows, err := s.fanficRepo.ListChapters(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("fanfic chapters: %w", err)
	}

	chapters := make([]dto.FanficChapterSummary, len(chapterRows))
	for i, ch := range chapterRows {
		chapters[i] = ch.ToResponse()
	}

	viewerBlocked := false
	readingProgress := 0
	if viewer.ID != uuid.Nil {
		viewerBlocked, err = s.blockSvc.IsBlockedEither(ctx, viewer.ID, row.Author.ID)
		if err != nil {
			return nil, fmt.Errorf("block check: %w", err)
		}

		readingProgress, err = s.fanficRepo.GetReadingProgress(ctx, spec.FanficUserRef{UserID: viewer.ID, FanficID: id})
		if err != nil {
			return nil, fmt.Errorf("reading progress: %w", err)
		}
	}

	places, err := s.seriesRepo.ListPlaces(ctx, spec.SeriesPlacesLookup{FanficID: id, ViewerID: viewer.ID, SignedIn: viewer.ID != uuid.Nil})
	if err != nil {
		return nil, fmt.Errorf("fanfic series: %w", err)
	}

	series := make([]dto.SeriesPlaceResponse, 0, len(places))
	for _, place := range places {
		series = append(series, dto.SeriesPlaceResponse{
			ID:        place.SeriesID,
			Title:     place.Title,
			Position:  place.Position,
			PartCount: place.PartCount,
		})
	}

	inspiredBy, inspired, err := s.inspirationLinks(ctx, id, viewer.ID)
	if err != nil {
		return nil, err
	}

	detail := &dto.FanficDetailResponse{
		FanficResponse:  row.ToResponse(batch.For(id)),
		Notes:           row.Notes,
		AllowDownload:   row.AllowDownload,
		Chapters:        chapters,
		ReadingProgress: readingProgress,
		ViewerBlocked:   viewerBlocked,
		Series:          series,
		InspiredBy:      inspiredBy,
		Inspired:        inspired,
		CanEdit:         viewer.ID != uuid.Nil && (row.Author.ID == viewer.ID || s.canEditAny(ctx, viewer.ID)),
		CanAddChapter:   viewer.ID != uuid.Nil && row.Author.ID == viewer.ID,
	}

	if viewer.ID != uuid.Nil {
		if err := s.fillViewerShelf(ctx, detail, viewer.ID); err != nil {
			return nil, err
		}
	}

	return detail, nil
}

func (s *service) inspirationLinks(ctx context.Context, id, viewerID uuid.UUID) ([]dto.InspirationResponse, []dto.InspirationResponse, error) {
	links, err := s.inspirationRepo.ListLinks(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("fanfic inspirations: %w", err)
	}

	inspiredBy := []dto.InspirationResponse{}
	inspired := []dto.InspirationResponse{}
	for _, link := range links {
		visible := link.Author.ID == viewerID ||
			(link.Status != statusDraft && (link.Visibility == defaultVisibility || viewerID != uuid.Nil))
		if !visible {
			continue
		}

		entry := dto.InspirationResponse{
			ID:     link.ID,
			Title:  link.Title,
			Author: dto.UserResponse{ID: link.Author.ID, Username: link.Author.Username, DisplayName: link.Author.DisplayName},
		}
		if link.Direction == "from" {
			inspiredBy = append(inspiredBy, entry)
			continue
		}

		inspired = append(inspired, entry)
	}

	return inspiredBy, inspired, nil
}

func (s *service) fillViewerShelf(ctx context.Context, detail *dto.FanficDetailResponse, viewerID uuid.UUID) error {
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
		detail.ViewerBookmark = &dto.BookmarkResponse{
			Notes:     bookmark.Notes,
			IsPrivate: bookmark.IsPrivate,
			IsRec:     bookmark.IsRec,
			CreatedAt: bookmark.CreatedAt.UTC().Format(time.RFC3339),
			UpdatedAt: bookmark.UpdatedAt.UTC().Format(time.RFC3339),
		}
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

func (s *service) authorise(ctx context.Context, id, userID uuid.UUID, perm authz.Permission) (uuid.UUID, bool, error) {
	authorID, err := s.fanficRepo.GetAuthorID(ctx, id)
	if errors.Is(err, daoerr.ErrNotFound) {
		return uuid.Nil, false, ErrNotFound
	}
	if err != nil {
		return uuid.Nil, false, err
	}

	asAdmin := authorID != userID
	if asAdmin && !s.authz.Can(ctx, userID, perm) {
		return uuid.Nil, false, ErrNotAuthor
	}

	return authorID, asAdmin, nil
}

func (s *service) UpdateFanfic(ctx context.Context, id, userID uuid.UUID, req dto.UpdateFanficRequest) error {
	authorID, asAdmin, err := s.authorise(ctx, id, userID, authz.PermEditAnyFanfic)
	if err != nil {
		return err
	}

	before, err := s.fanficRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("fanfic before edit: %w", err)
	}
	if before == nil {
		return ErrNotFound
	}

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

	beforeRelations, err := s.fanficRepo.GetRelationsBatch(ctx, []uuid.UUID{id})
	if err != nil {
		return fmt.Errorf("fanfic relations before edit: %w", err)
	}

	relations, err := s.relations(ctx, authorID, keptFrom(beforeRelations.For(id)), req.Warnings, req.Genres, req.Tags, req.CategoryIDs, req.Characters)
	if err != nil {
		return err
	}

	inspirations, err := s.checkInspirations(ctx, id, authorID, req.InspiredByIDs)
	if err != nil {
		return err
	}

	update := spec.FanficUpdate{ID: id, UserID: userID, AsAdmin: asAdmin, FanficFields: fields, Relations: relations}

	firstPublished, err := s.fanficRepo.UpdateWithDetails(ctx, update)
	if errors.Is(err, daoerr.ErrNotFound) {
		return ErrUnknownCategory
	}
	if err != nil {
		return err
	}

	added, err := s.inspirationRepo.Replace(ctx, spec.FanficInspirations{FanficID: id, InspiredByIDs: inspirations})
	if err != nil {
		return err
	}

	story := subscription.StoryRef{ID: id, AuthorID: authorID, Title: fields.Title}
	places := subscription.StoryPlaces{CategoryIDs: relations.CategoryIDs, Characters: relations.Characters}
	switch {
	case firstPublished:
		s.notifyInspired(ctx, story, inspirations)
	case fields.Status != statusDraft:
		s.notifyInspired(ctx, story, added)
		s.subscriptions.StoryChanged(ctx, story, placesBefore(beforeRelations.For(id)), places)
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

		s.mentionSvc.NotifyAsync(ctx, mention.Reference{Kind: mention.KindFanfic, EntityID: id}, authorID, fields.Summary+"\n"+firstChapterBody)
		s.subscriptions.StoryPosted(ctx, story, places)
	}

	return nil
}

func placesBefore(relations model.FanficRelations) subscription.StoryPlaces {
	places := subscription.StoryPlaces{
		CategoryIDs: make([]uuid.UUID, 0, len(relations.Categories)),
		Characters:  make([]spec.FanficCharacterChoice, 0, len(relations.Characters)),
	}

	for _, category := range relations.Categories {
		places.CategoryIDs = append(places.CategoryIDs, category.ID)
	}

	for _, character := range relations.Characters {
		places.Characters = append(places.Characters, spec.FanficCharacterChoice{CharacterID: character.ID, PairingGroup: character.PairingGroup})
	}

	return places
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

		if row == nil || row.Status == statusDraft || !s.readable(ctx, row, authorID) {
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
	first, err := s.fanficRepo.GetChapter(ctx, spec.FanficChapterLookup{FanficID: fanficID, ChapterNum: 1})
	if err != nil {
		return "", fmt.Errorf("fanfic first chapter: %w", err)
	}
	if first == nil {
		return "", nil
	}

	return first.Body, nil
}

func (s *service) StoryForDownload(ctx context.Context, id, viewerID uuid.UUID) (*dto.StoryDownload, error) {
	whole, err := s.fanficRepo.LoadWhole(ctx, id)
	if err != nil {
		return nil, err
	}
	if whole == nil || whole.Row == nil || !whole.Row.AllowDownload || whole.Row.Status == statusDraft || !s.readable(ctx, whole.Row, viewerID) {
		return nil, ErrNotFound
	}

	row := whole.Row
	author := row.Author.DisplayName
	if strings.TrimSpace(author) == "" {
		author = row.Author.Username
	}

	story := &dto.StoryDownload{
		ID:          row.ID,
		URL:         strings.TrimSuffix(s.settingsSvc.Get(ctx, config.SettingBaseURL), "/") + "/stories/" + row.ID.String(),
		SiteName:    s.settingsSvc.Get(ctx, config.SettingSiteName),
		Title:       row.Title,
		Author:      author,
		Summary:     row.Summary,
		Notes:       row.Notes,
		Rating:      row.Rating,
		Language:    row.Language,
		Complete:    row.Status == statusComplete,
		Words:       row.WordCount,
		Warnings:    whole.Relations.Warnings[id],
		Genres:      whole.Relations.Genres[id],
		Tags:        whole.Relations.Tags[id],
		UpdatedAt:   row.UpdatedAt,
		Chapters:    make([]dto.DownloadChapter, 0, len(whole.Chapters)),
		Fandoms:     []string{},
		Characters:  []string{},
		PublishedAt: "",
	}
	if row.PublishedAt != nil {
		story.PublishedAt = *row.PublishedAt
	}

	for _, category := range whole.Relations.Categories[id] {
		story.Fandoms = append(story.Fandoms, category.Name)
	}
	for _, character := range whole.Relations.Characters[id] {
		story.Characters = append(story.Characters, character.Name)
	}
	for _, chapter := range whole.Chapters {
		story.Chapters = append(story.Chapters, dto.DownloadChapter{Title: chapter.Title, Body: chapter.Body})
	}

	return story, nil
}

func (s *service) BackupStories(ctx context.Context, authorID uuid.UUID) ([]dto.BackupStory, error) {
	ids, err := s.fanficRepo.ListIDsByAuthor(ctx, authorID)
	if err != nil {
		return nil, err
	}

	stories := make([]dto.BackupStory, 0, len(ids))
	for _, id := range ids {
		whole, err := s.fanficRepo.LoadWhole(ctx, id)
		if err != nil {
			return nil, err
		}
		if whole == nil || whole.Row == nil {
			continue
		}

		story, err := s.backupStory(ctx, whole)
		if err != nil {
			return nil, err
		}
		stories = append(stories, story)
	}

	return stories, nil
}

func (s *service) backupStory(ctx context.Context, whole *model.FanficWhole) (dto.BackupStory, error) {
	row := whole.Row
	id := row.ID

	story := dto.BackupStory{
		Title:         row.Title,
		Summary:       row.Summary,
		Notes:         row.Notes,
		Rating:        row.Rating,
		Language:      row.Language,
		Status:        row.Status,
		IsOneshot:     row.IsOneshot,
		Visibility:    row.Visibility,
		AllowDownload: row.AllowDownload,
		Warnings:      whole.Relations.Warnings[id],
		Genres:        whole.Relations.Genres[id],
		Tags:          whole.Relations.Tags[id],
		Categories:    []dto.BackupCategory{},
		Characters:    []dto.BackupCharacter{},
		Chapters:      make([]dto.BackupChapter, 0, len(whole.Chapters)),
		UpdatedAt:     row.UpdatedAt,
	}
	if row.PublishedAt != nil {
		story.PublishedAt = *row.PublishedAt
	}

	categoryIDs := make([]uuid.UUID, 0, len(whole.Relations.Categories[id]))
	for _, category := range whole.Relations.Categories[id] {
		categoryIDs = append(categoryIDs, category.ID)
	}
	categories, err := s.categoryRepo.ListByIDs(ctx, categoryIDs)
	if err != nil {
		return dto.BackupStory{}, err
	}
	names := make(map[uuid.UUID]string, len(categories))
	for _, category := range categories {
		names[category.ID] = category.Name
		mediaType := ""
		if category.MediaType != nil {
			mediaType = *category.MediaType
		}
		story.Categories = append(story.Categories, dto.BackupCategory{Name: category.Name, Kind: category.Kind, MediaType: mediaType})
	}

	characterIDs := make([]uuid.UUID, 0, len(whole.Relations.Characters[id]))
	groups := make(map[uuid.UUID]*int, len(whole.Relations.Characters[id]))
	for _, character := range whole.Relations.Characters[id] {
		characterIDs = append(characterIDs, character.ID)
		groups[character.ID] = character.PairingGroup
	}
	characters, err := s.characterRepo.ListByIDs(ctx, characterIDs)
	if err != nil {
		return dto.BackupStory{}, err
	}
	for _, character := range characters {
		story.Characters = append(story.Characters, dto.BackupCharacter{
			Name:         character.Name,
			Category:     names[character.CategoryID],
			IsOriginal:   character.IsOriginal,
			PairingGroup: groups[character.ID],
		})
	}

	for _, chapter := range whole.Chapters {
		story.Chapters = append(story.Chapters, dto.BackupChapter{Title: chapter.Title, Body: chapter.Body})
	}

	if key, ok := strings.CutPrefix(row.Cover.URL, "/uploads/"); ok && key != "" {
		story.CoverKey = key
		story.Cover = "covers/" + id.String() + path.Ext(key)
	}

	return story, nil
}

func (s *service) DeleteFanfic(ctx context.Context, id, userID uuid.UUID) error {
	authorID, asAdmin, err := s.authorise(ctx, id, userID, authz.PermDeleteAnyFanfic)
	if err != nil {
		return err
	}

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
		Ratings:        params.Ratings(),
		Language:       params.Language,
		Status:         params.StatusFilter(),
		GenreA:         params.GenreA,
		GenreB:         params.GenreB,
		WithoutGenre:   params.WithoutGenre,
		Tag:            strings.TrimSpace(params.Tag),
		Characters:     params.Characters,
		Pairing:        params.Pairing,
		WithoutChars:   params.WithoutCharacters,
		WithoutPairing: params.WithoutPairing,
		MinWords:       minWords,
		MaxWords:       maxWords,
		UpdatedSince:   params.UpdatedSince(s.now()),
		Sort:           params.Sort,
		WithFacets:     params.WithFacets,
		ExcludeUserIDs: blockedIDs,
		Limit:          params.Limit,
		Offset:         params.Offset,
	}

	if filter.CategoryID != nil {
		category, err := s.categoryRepo.GetByID(ctx, *filter.CategoryID)
		if err != nil {
			return filter, err
		}
		if category != nil && category.MergedInto != nil {
			filter.CategoryID = category.MergedInto
		}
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

	rows, total, facets, err := s.fanficRepo.List(ctx, filter)
	if err != nil {
		return nil, err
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

	return list, nil
}

func (s *service) matchingStoryIDs(ctx context.Context, query string, filter spec.FanficListFilter) ([]uuid.UUID, bool, error) {
	results, err := s.searchRepo.QuickSearch(ctx, spec.QuickSearchQuery{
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

		result.Items = append(result.Items, dto.ReadingItemResponse{Fanfic: fanfic, ChapterNumber: row.ChapterNumber, UpdatedAt: row.UpdatedAt})
	}

	return result, nil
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

func (s *service) buildFanficList(ctx context.Context, rows []model.Fanfic, total, limit, offset int) (*dto.FanficListResponse, error) {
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
		resp := r.ToResponse(batch.For(r.ID))
		if clipped := text.ClampRunes(resp.Summary, listSummaryRunes); len(clipped) != len(resp.Summary) {
			resp.Summary = clipped + "..."
		}
		fanfics[i] = resp
	}

	return &dto.FanficListResponse{
		Fanfics: fanfics,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
	}, nil
}

func (s *service) UploadCoverImage(ctx context.Context, fanficID, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	if _, _, err := s.authorise(ctx, fanficID, userID, authz.PermEditAnyFanfic); err != nil {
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
	if _, _, err := s.authorise(ctx, fanficID, userID, authz.PermEditAnyFanfic); err != nil {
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

	body, err := sanitiseBody(req.Body)
	if err != nil {
		return uuid.Nil, err
	}
	if body == "" {
		return uuid.Nil, ErrEmptyBody
	}

	chapterID, err := s.fanficRepo.CreateChapterWithCount(ctx, spec.NewChapter{
		FanficID:  fanficID,
		Title:     strings.TrimSpace(req.Title),
		Body:      body,
		WordCount: countWords(body),
	})
	if err != nil {
		return uuid.Nil, err
	}

	if story.Status != statusDraft {
		place, err := s.fanficRepo.GetChapterPlace(ctx, chapterID)
		if err != nil {
			logger.Ctx(ctx).Error().Err(err).Str("chapter_id", chapterID.String()).Msg("new chapter could not be placed, subscribers were not told about it")

			return chapterID, nil
		}

		s.subscriptions.ChapterPosted(ctx, subscription.StoryRef{ID: fanficID, AuthorID: story.Author.ID, Title: story.Title}, chapterID, place.ChapterNum)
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

	if story.Status == statusDraft {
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

	fanfic, err := s.loadReadable(ctx, fanficID, viewerID)
	if err != nil {
		return nil, err
	}

	ch, err := s.fanficRepo.GetChapter(ctx, spec.FanficChapterLookup{FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return nil, err
	}
	if ch == nil {
		return nil, ErrChapterNotFound
	}

	if viewerID != uuid.Nil {
		err := s.fanficRepo.SetReadingProgress(ctx, spec.FanficReadingProgress{UserID: viewerID, FanficID: fanficID, ChapterNum: chapterNumber})
		if err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("fanfic_id", fanficID.String()).Msg("reading progress not saved")
		}
	}

	return &dto.FanficChapterResponse{
		ID:         ch.ID,
		ChapterNum: ch.ChapterNum,
		Title:      ch.Title,
		Body:       ch.Body,
		WordCount:  ch.WordCount,
		HasPrev:    chapterNumber > 1,
		HasNext:    chapterNumber < fanfic.ChapterCount,
		CreatedAt:  ch.CreatedAt,
		UpdatedAt:  ch.UpdatedAt,
	}, nil
}

func (s *service) chapterAuthor(ctx context.Context, chapterID, userID uuid.UUID, perm authz.Permission) (uuid.UUID, uuid.UUID, bool, error) {
	place, err := s.fanficRepo.GetChapterPlace(ctx, chapterID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return uuid.Nil, uuid.Nil, false, ErrChapterNotFound
	}
	if err != nil {
		return uuid.Nil, uuid.Nil, false, err
	}

	authorID, asAdmin, err := s.authorise(ctx, place.FanficID, userID, perm)
	if err != nil {
		return uuid.Nil, uuid.Nil, false, err
	}

	return place.FanficID, authorID, asAdmin, nil
}

func (s *service) UpdateChapter(ctx context.Context, chapterID, userID uuid.UUID, req dto.UpdateChapterRequest) error {
	fanficID, authorID, asAdmin, err := s.chapterAuthor(ctx, chapterID, userID, authz.PermEditAnyFanfic)
	if err != nil {
		return err
	}

	body, err := sanitiseBody(req.Body)
	if err != nil {
		return err
	}
	if body == "" {
		return ErrEmptyBody
	}

	chapterUpdate := spec.ChapterUpdate{
		ID:        chapterID,
		FanficID:  fanficID,
		Title:     strings.TrimSpace(req.Title),
		Body:      body,
		WordCount: countWords(body),
	}

	if err := s.fanficRepo.UpdateChapterWithCount(ctx, chapterUpdate); err != nil {
		return err
	}

	if asAdmin {
		s.writeAudit(ctx, audit.NewEntry{
			ActorID:    userID,
			Action:     audit.ActionFanficChapterUpdateAdmin,
			TargetType: audit.TargetFanficChapter,
			TargetID:   chapterID.String(),
			Details:    fmt.Sprintf("title=%s,word_count=%d", chapterUpdate.Title, chapterUpdate.WordCount),
			SubjectID:  authorID,
		})
	}

	return nil
}

func (s *service) DeleteChapter(ctx context.Context, chapterID, userID uuid.UUID) error {
	_, authorID, asAdmin, err := s.chapterAuthor(ctx, chapterID, userID, authz.PermDeleteAnyFanfic)
	if err != nil {
		return err
	}

	if err := s.fanficRepo.DeleteChapterWithCount(ctx, chapterID); err != nil {
		return err
	}

	action := audit.ActionFanficChapterDelete
	if asAdmin {
		action = audit.ActionFanficChapterDeleteAdmin
	}

	s.writeAudit(ctx, audit.NewEntry{
		ActorID:    userID,
		Action:     action,
		TargetType: audit.TargetFanficChapter,
		TargetID:   chapterID.String(),
		SubjectID:  authorID,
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

func (s *service) CreateComment(ctx context.Context, fanficID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	fanfic, err := s.loadReadable(ctx, fanficID, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if fanfic.Status == statusDraft {
		return uuid.Nil, ErrNotFound
	}

	return s.commentSvc.Create(ctx, spec.CommentTarget{Kind: spec.CommentKindFanfic, ID: fanficID}, userID, req, files)
}

func (s *service) readableChapter(ctx context.Context, chapterID, viewerID uuid.UUID) (*model.ChapterPlace, *model.Fanfic, error) {
	place, err := s.fanficRepo.GetChapterPlace(ctx, chapterID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, nil, ErrChapterNotFound
	}
	if err != nil {
		return nil, nil, err
	}

	fanfic, err := s.loadReadable(ctx, place.FanficID, viewerID)
	if err != nil {
		return nil, nil, err
	}

	return place, fanfic, nil
}

func (s *service) ListChapterComments(ctx context.Context, chapterID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error) {
	if _, _, err := s.readableChapter(ctx, chapterID, viewerID); err != nil {
		return nil, err
	}

	return s.commentSvc.Thread(ctx, spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapterID}, viewerID, page)
}

func (s *service) CreateChapterComment(ctx context.Context, chapterID, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	_, fanfic, err := s.readableChapter(ctx, chapterID, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if fanfic.Status == statusDraft {
		return uuid.Nil, ErrNotFound
	}

	return s.commentSvc.Create(ctx, spec.CommentTarget{Kind: spec.CommentKindChapter, ID: chapterID}, userID, req, files)
}

func (s *service) GetChapterPlace(ctx context.Context, chapterID, viewerID uuid.UUID) (*dto.ChapterPlaceResponse, error) {
	place, _, err := s.readableChapter(ctx, chapterID, viewerID)
	if err != nil {
		return nil, err
	}

	return &dto.ChapterPlaceResponse{FanficID: place.FanficID, ChapterNum: place.ChapterNum}, nil
}

func (s *service) PruneViews(ctx context.Context) (int64, error) {
	return s.fanficRepo.DeleteViewsBefore(ctx, s.now().Add(-48*time.Hour))
}
