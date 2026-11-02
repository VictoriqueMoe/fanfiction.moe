package fanfic

import (
	"context"
	"errors"
	"fmt"
	"io"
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
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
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
		ListFanfics(ctx context.Context, viewerID uuid.UUID, params fanficparams.ListParams) (*dto.FanficListResponse, error)
		ListFanficsByAuthor(ctx context.Context, authorID, viewerID uuid.UUID, page bounds.Page) (*dto.FanficListResponse, error)
		ListReading(ctx context.Context, userID uuid.UUID) (*dto.ReadingListResponse, error)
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
		fanficRepo    repository.FanficRepository
		searchRepo    repository.SearchRepository
		categoryRepo  repository.CategoryRepository
		userRepo      repository.UserRepository
		auditRepo     repository.AuditLogRepository
		authz         authz.Service
		blockSvc      block.Service
		mentionSvc    mention.Service
		commentSvc    comment.Service
		uploadSvc     upload.Service
		settingsSvc   settings.Service
		contentFilter *contentfilter.Manager
		viewHasher    *viewhash.Hasher
		now           func() time.Time
	}
)

func NewService(
	fanficRepo repository.FanficRepository,
	searchRepo repository.SearchRepository,
	categoryRepo repository.CategoryRepository,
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
) Service {
	return &service{
		fanficRepo:    fanficRepo,
		searchRepo:    searchRepo,
		categoryRepo:  categoryRepo,
		userRepo:      userRepo,
		auditRepo:     auditRepo,
		authz:         authzSvc,
		blockSvc:      blockSvc,
		mentionSvc:    mentionSvc,
		commentSvc:    commentSvc,
		uploadSvc:     uploadSvc,
		settingsSvc:   settingsSvc,
		contentFilter: contentFilter,
		viewHasher:    viewHasher,
		now:           time.Now,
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
	if !slices.ContainsFunc(languages, func(l model.LanguageRow) bool { return l.Code == fields.Language }) {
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

func (s *service) resolveCategories(ctx context.Context, raw []uuid.UUID) ([]uuid.UUID, error) {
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

	byID := make(map[uuid.UUID]model.CategoryRow, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}

	resolved := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		row, ok := byID[id]
		if !ok {
			return nil, ErrUnknownCategory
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

func (s *service) resolveCharacters(ctx context.Context, categoryIDs []uuid.UUID, raw []dto.FanficCharacterChoice) ([]spec.FanficCharacterChoice, error) {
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

	rows, err := s.categoryRepo.ListCharactersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]model.CharacterRow, len(rows))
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

func (s *service) relations(ctx context.Context, warnings, genres, tags []string, categoryIDs []uuid.UUID, characters []dto.FanficCharacterChoice) (spec.FanficRelations, error) {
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

	resolvedCategories, err := s.resolveCategories(ctx, categoryIDs)
	if err != nil {
		return spec.FanficRelations{}, err
	}

	resolvedCharacters, err := s.resolveCharacters(ctx, resolvedCategories, characters)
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
	body := strings.TrimSpace(htmlPolicy().Sanitize(raw))
	if len(body) > maxBodyBytes {
		return "", ErrBodyTooLong
	}

	return body, nil
}

func fanficUpdateDetails(before *model.FanficRow, update spec.FanficUpdate) string {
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

	relations, err := s.relations(ctx, req.Warnings, req.Genres, req.Tags, req.CategoryIDs, req.Characters)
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

	if fields.Status != statusDraft {
		s.mentionSvc.NotifyAsync(ctx, mention.Reference{Kind: mention.KindFanfic, EntityID: created}, userID, fields.Summary+"\n"+body)
	}

	return created, nil
}

func (s *service) canEditAny(ctx context.Context, viewerID uuid.UUID) bool {
	return viewerID != uuid.Nil && s.authz.Can(ctx, viewerID, authz.PermEditAnyFanfic)
}

func (s *service) readable(ctx context.Context, row *model.FanficRow, viewerID uuid.UUID) bool {
	if row.UserID == viewerID {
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

func (s *service) loadReadable(ctx context.Context, id, viewerID uuid.UUID) (*model.FanficRow, error) {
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
		viewerBlocked, err = s.blockSvc.IsBlockedEither(ctx, viewer.ID, row.UserID)
		if err != nil {
			return nil, fmt.Errorf("block check: %w", err)
		}

		readingProgress, err = s.fanficRepo.GetReadingProgress(ctx, spec.FanficUserRef{UserID: viewer.ID, FanficID: id})
		if err != nil {
			return nil, fmt.Errorf("reading progress: %w", err)
		}
	}

	return &dto.FanficDetailResponse{
		FanficResponse:  row.ToResponse(batch.For(id)),
		Notes:           row.Notes,
		AllowDownload:   row.AllowDownload,
		Chapters:        chapters,
		ReadingProgress: readingProgress,
		ViewerBlocked:   viewerBlocked,
	}, nil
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

	relations, err := s.relations(ctx, req.Warnings, req.Genres, req.Tags, req.CategoryIDs, req.Characters)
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
	}

	return nil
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
		SearchScope:  spec.SearchScope{Language: filter.Language, SignedIn: filter.SignedIn, Adult: true},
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

func (s *service) ListFanficsByAuthor(ctx context.Context, authorID, viewerID uuid.UUID, page bounds.Page) (*dto.FanficListResponse, error) {
	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, viewerID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	rows, total, _, err := s.fanficRepo.List(ctx, spec.FanficListFilter{
		ViewerID:         viewerID,
		SignedIn:         viewerID != uuid.Nil,
		IncludeOwnDrafts: authorID == viewerID,
		AuthorID:         &authorID,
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

	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	ids := make([]uuid.UUID, len(progress))
	for i, row := range progress {
		ids[i] = row.FanficID
	}

	rows, _, _, err := s.fanficRepo.List(ctx, spec.FanficListFilter{
		ViewerID:       userID,
		SignedIn:       true,
		Ratings:        fanficparams.ListParams{Rating: "all"}.Ratings(),
		Sort:           fanficparams.SortUpdated,
		ExcludeUserIDs: blockedIDs,
		IDs:            ids,
		Limit:          readingListLimit,
	})
	if err != nil {
		return nil, err
	}

	list, err := s.buildFanficList(ctx, rows, len(rows), readingListLimit, 0)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]dto.FanficResponse, len(list.Fanfics))
	for _, fanfic := range list.Fanfics {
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

func (s *service) buildFanficList(ctx context.Context, rows []model.FanficRow, total, limit, offset int) (*dto.FanficListResponse, error) {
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
	authorID, err := s.fanficRepo.GetAuthorID(ctx, fanficID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return uuid.Nil, ErrNotFound
	}
	if err != nil {
		return uuid.Nil, err
	}
	if authorID != userID {
		return uuid.Nil, ErrNotAuthor
	}

	body, err := sanitiseBody(req.Body)
	if err != nil {
		return uuid.Nil, err
	}
	if body == "" {
		return uuid.Nil, ErrEmptyBody
	}

	return s.fanficRepo.CreateChapterWithCount(ctx, spec.NewChapter{
		FanficID:  fanficID,
		Title:     strings.TrimSpace(req.Title),
		Body:      body,
		WordCount: countWords(body),
	})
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

func (s *service) readableChapter(ctx context.Context, chapterID, viewerID uuid.UUID) (*model.ChapterPlace, *model.FanficRow, error) {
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
