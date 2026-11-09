package admin

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/giphy/banlist"

	"github.com/google/uuid"
)

func (s *service) ListBannedGiphy(ctx context.Context) (*dto.BannedGiphyListResponse, error) {
	entries, err := s.giphyBanlist.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.BannedGiphyEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, dto.BannedGiphyEntry{
			Kind:      string(e.Kind),
			Value:     e.Value,
			Reason:    e.Reason,
			CreatedAt: e.CreatedAt,
			CreatedBy: e.CreatedBy,
		})
	}
	return &dto.BannedGiphyListResponse{Entries: out}, nil
}

func (s *service) AddBannedGiphy(ctx context.Context, actorID uuid.UUID, req dto.AddBannedGiphyRequest) (*dto.AddBannedGiphyResponse, error) {
	actor := actorID.String()

	entry, err := s.giphyBanlist.AddFromInput(ctx, banlist.AddRequest{Input: req.Input, Kind: req.Kind, Reason: req.Reason, CreatedBy: &actor})
	if err != nil {
		return nil, err
	}

	s.auditDetails(ctx, actorID, audit.ActionBannedGifCreate, audit.TargetBannedGif, entry.Value, fmt.Sprintf("kind=%s id=%s", entry.Kind, entry.Value))

	return &dto.AddBannedGiphyResponse{
		Entry: dto.BannedGiphyEntry{
			Kind:      string(entry.Kind),
			Value:     entry.Value,
			Reason:    entry.Reason,
			CreatedBy: entry.CreatedBy,
		},
	}, nil
}

func (s *service) RemoveBannedGiphy(ctx context.Context, actorID uuid.UUID, kind, value string) error {
	k := banlist.Kind(kind)

	if err := s.giphyBanlist.Remove(ctx, k, value); err != nil {
		return err
	}

	s.auditDetails(ctx, actorID, audit.ActionBannedGifDelete, audit.TargetBannedGif, value, fmt.Sprintf("kind=%s id=%s", k, value))

	return nil
}
