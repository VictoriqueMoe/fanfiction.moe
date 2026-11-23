package fanfic

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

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

func (s *service) SuggestTags(ctx context.Context, reader spec.Reader, search string, page bounds.Page) (*dto.TagSuggestionListResponse, error) {
	search = strings.TrimSpace(search)
	if search == "" {
		return &dto.TagSuggestionListResponse{Tags: []dto.TagSuggestionResponse{}}, nil
	}

	blockedIDs, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, fmt.Errorf("blocked users: %w", err)
	}

	uses, err := s.fanficRepo.SuggestTags(ctx, spec.TagSuggestionQuery{Reader: reader, ExcludeUserIDs: blockedIDs, Search: search, Limit: page.Limit()})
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
