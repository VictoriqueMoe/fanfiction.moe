package fanfic

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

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
