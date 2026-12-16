package fanfic

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/subscription"

	"github.com/google/uuid"
)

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

		s.subscriptions.ChapterPosted(ctx, subscription.StoryRef{ID: fanficID, AuthorID: story.Author.ID, Title: story.Title, Language: story.Language, Anonymous: story.Anonymous}, chapterID, ref.ChapterNum)
	}

	return chapterID, nil
}

func (s *service) GetChapter(ctx context.Context, fanficID uuid.UUID, chapterNumber int, viewerID uuid.UUID) (*dto.FanficChapterResponse, error) {
	if chapterNumber < 1 {
		return nil, ErrInvalidChapterPage
	}

	found, err := s.fanficRepo.GetChapter(ctx, spec.FanficChapterLookup{FanficID: fanficID, ChapterNum: chapterNumber})
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, ErrNotFound
	}

	readable, err := s.readable(ctx, found.AuthorID, found.Status, found.Visibility, viewerID)
	if err != nil {
		return nil, err
	}
	if !readable {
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
		ShowAsUpdate:    req.ShowAsUpdate,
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

func (s *service) readableChapter(ctx context.Context, chapterID, viewerID uuid.UUID) (*model.ChapterRef, error) {
	ref, err := s.fanficRepo.GetChapterRef(ctx, chapterID)
	if errors.Is(err, daoerr.ErrNotFound) {
		return nil, ErrChapterNotFound
	}
	if err != nil {
		return nil, err
	}

	readable, err := s.readable(ctx, ref.AuthorID, ref.Status, ref.Visibility, viewerID)
	if err != nil {
		return nil, err
	}
	if !readable {
		return nil, ErrNotFound
	}

	return ref, nil
}

func (s *service) GetChapterRef(ctx context.Context, chapterID, viewerID uuid.UUID) (*dto.ChapterRefResponse, error) {
	ref, err := s.readableChapter(ctx, chapterID, viewerID)
	if err != nil {
		return nil, err
	}

	return &dto.ChapterRefResponse{FanficID: ref.FanficID, ChapterNum: ref.ChapterNum}, nil
}
