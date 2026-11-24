package fanfic

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/subscription"

	"github.com/google/uuid"
)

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
		CoverCaption:  req.CoverCaption,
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
		story := subscription.StoryRef{ID: created, AuthorID: userID, Title: fields.Title, Language: fields.Language}
		s.subscriptions.StoryPosted(ctx, story, saved)
		go s.notifyInspired(context.WithoutCancel(ctx), story, added)
	}

	return created, nil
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

	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, viewer.ID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	memberships, err := s.seriesRepo.ListForFanfic(ctx, spec.FanficSeriesLookup{FanficID: id, ViewerID: viewer.ID, ExcludeUserIDs: blockedIDs})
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
		CoverCaption:  req.CoverCaption,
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

	story := subscription.StoryRef{ID: id, AuthorID: authorID, Title: fields.Title, Language: fields.Language}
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
	if whole == nil || !whole.AllowDownload || whole.Status == model.FanficStatusDraft {
		return nil, ErrNotFound
	}

	readable, err := s.readable(ctx, whole.Author.ID, whole.Status, whole.Visibility, viewerID)
	if err != nil {
		return nil, err
	}
	if !readable {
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
