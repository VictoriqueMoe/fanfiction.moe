package subscription

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
)

type (
	Service interface {
		Subscribe(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) error
		Unsubscribe(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) error
		IsSubscribed(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) (bool, error)
		List(ctx context.Context, userID uuid.UUID) (*dto.SubscriptionListResponse, error)

		ChapterPosted(ctx context.Context, story StoryRef, chapterID uuid.UUID, chapterNumber int)
		StoryPosted(ctx context.Context, story StoryRef)
		SeriesGrew(ctx context.Context, seriesID uuid.UUID, seriesTitle string, story StoryRef)
	}

	StoryRef struct {
		ID       uuid.UUID
		AuthorID uuid.UUID
		Title    string
	}

	followed struct {
		ownerID  uuid.UUID
		title    string
		username string
	}

	service struct {
		repo         repository.SubscriptionRepository
		fanficRepo   repository.FanficRepository
		seriesRepo   repository.SeriesRepository
		userRepo     repository.UserRepository
		blockSvc     block.Service
		notification notification.Service
	}
)

const (
	draftStatus = "draft"
)

func NewService(
	repo repository.SubscriptionRepository,
	fanficRepo repository.FanficRepository,
	seriesRepo repository.SeriesRepository,
	userRepo repository.UserRepository,
	blockSvc block.Service,
	notificationSvc notification.Service,
) Service {
	return &service{
		repo:         repo,
		fanficRepo:   fanficRepo,
		seriesRepo:   seriesRepo,
		userRepo:     userRepo,
		blockSvc:     blockSvc,
		notification: notificationSvc,
	}
}

func (s *service) ownerOf(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) (followed, error) {
	switch target.TargetKind {
	case spec.SubscriptionFanfic:
		story, err := s.fanficRepo.GetByID(ctx, target.TargetID)
		if err != nil {
			return followed{}, fmt.Errorf("load story: %w", err)
		}

		if story == nil || (story.Status == draftStatus && story.UserID != userID) {
			return followed{}, ErrNotFound
		}

		return followed{ownerID: story.UserID, title: story.Title}, nil
	case spec.SubscriptionSeries:
		series, err := s.seriesRepo.Get(ctx, target.TargetID)
		if errors.Is(err, daoerr.ErrNotFound) {
			return followed{}, ErrNotFound
		}

		if err != nil {
			return followed{}, fmt.Errorf("load series: %w", err)
		}

		return followed{ownerID: series.UserID, title: series.Title}, nil
	case spec.SubscriptionUser:
		member, err := s.userRepo.GetByID(ctx, target.TargetID)
		if err != nil {
			return followed{}, fmt.Errorf("load member: %w", err)
		}

		if member == nil {
			return followed{}, ErrNotFound
		}

		return followed{ownerID: member.ID, title: member.DisplayLabel(), username: member.Username}, nil
	}

	return followed{}, ErrUnknownKind
}

func (s *service) Subscribe(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) error {
	if target.TargetKind == spec.SubscriptionUser && target.TargetID == userID {
		return ErrCannotFollowSelf
	}

	owner, err := s.ownerOf(ctx, userID, target)
	if err != nil {
		return err
	}

	blocked, err := s.blockSvc.IsBlockedEither(ctx, userID, owner.ownerID)
	if err != nil {
		return fmt.Errorf("block check: %w", err)
	}

	if blocked {
		return block.ErrUserBlocked
	}

	return s.repo.Subscribe(ctx, spec.SubscriptionRef{UserID: userID, TargetKind: target.TargetKind, TargetID: target.TargetID})
}

func (s *service) Unsubscribe(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) error {
	if !knownKind(target.TargetKind) {
		return ErrUnknownKind
	}

	_, err := s.repo.Unsubscribe(ctx, spec.SubscriptionRef{UserID: userID, TargetKind: target.TargetKind, TargetID: target.TargetID})

	return err
}

func (s *service) IsSubscribed(ctx context.Context, userID uuid.UUID, target spec.SubscriptionTarget) (bool, error) {
	if !knownKind(target.TargetKind) {
		return false, ErrUnknownKind
	}

	return s.repo.IsSubscribed(ctx, spec.SubscriptionRef{UserID: userID, TargetKind: target.TargetKind, TargetID: target.TargetID})
}

func (s *service) List(ctx context.Context, userID uuid.UUID) (*dto.SubscriptionListResponse, error) {
	rows, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := &dto.SubscriptionListResponse{Subscriptions: make([]dto.SubscriptionResponse, 0, len(rows))}
	for _, row := range rows {
		target := spec.SubscriptionTarget{TargetKind: spec.SubscriptionKind(row.TargetKind), TargetID: row.TargetID}
		owner, err := s.ownerOf(ctx, userID, target)
		if errors.Is(err, ErrNotFound) {
			continue
		}

		if err != nil {
			return nil, err
		}

		result.Subscriptions = append(result.Subscriptions, dto.SubscriptionResponse{
			Kind:      row.TargetKind,
			ID:        row.TargetID,
			Title:     owner.title,
			Username:  owner.username,
			CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	return result, nil
}

func (s *service) ChapterPosted(ctx context.Context, story StoryRef, chapterID uuid.UUID, chapterNumber int) {
	go s.fanOut(context.WithoutCancel(ctx), spec.SubscriptionTarget{TargetKind: spec.SubscriptionFanfic, TargetID: story.ID}, dto.NotifyParams{
		Type:          dto.NotifStoryUpdated,
		ReferenceID:   chapterID,
		ReferenceType: "chapter",
		ActorID:       story.AuthorID,
		EmailAction:   fmt.Sprintf("posted chapter %d of", chapterNumber),
		EmailTitle:    story.Title,
		EmailLink:     fmt.Sprintf("/stories/%s/chapters/%d", story.ID, chapterNumber),
	})
}

func (s *service) StoryPosted(ctx context.Context, story StoryRef) {
	go s.fanOut(context.WithoutCancel(ctx), spec.SubscriptionTarget{TargetKind: spec.SubscriptionUser, TargetID: story.AuthorID}, dto.NotifyParams{
		Type:          dto.NotifAuthorPosted,
		ReferenceID:   story.ID,
		ReferenceType: "fanfic",
		ActorID:       story.AuthorID,
		EmailAction:   "posted a new story,",
		EmailTitle:    story.Title,
		EmailLink:     "/stories/" + story.ID.String(),
	})
}

func (s *service) SeriesGrew(ctx context.Context, seriesID uuid.UUID, seriesTitle string, story StoryRef) {
	go s.fanOut(context.WithoutCancel(ctx), spec.SubscriptionTarget{TargetKind: spec.SubscriptionSeries, TargetID: seriesID}, dto.NotifyParams{
		Type:          dto.NotifSeriesUpdated,
		ReferenceID:   story.ID,
		ReferenceType: "fanfic",
		ActorID:       story.AuthorID,
		Message:       seriesTitle,
		EmailAction:   fmt.Sprintf("added a story to %s:", seriesTitle),
		EmailTitle:    story.Title,
		EmailLink:     "/stories/" + story.ID.String(),
	})
}

func (s *service) fanOut(ctx context.Context, target spec.SubscriptionTarget, base dto.NotifyParams) {
	subscribers, err := s.repo.ListSubscriberIDs(ctx, target)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("kind", string(target.TargetKind)).Str("target_id", target.TargetID.String()).Msg("subscribers could not be loaded, nobody was told about the update")

		return
	}

	if len(subscribers) == 0 {
		return
	}

	actor, err := s.userRepo.GetByID(ctx, base.ActorID)
	if err != nil || actor == nil {
		logger.Ctx(ctx).Error().Err(err).Str("actor_id", base.ActorID.String()).Msg("author could not be loaded, subscribers were not told about the update")

		return
	}

	base.EmailActor = actor.DisplayLabel()
	params := make([]dto.NotifyParams, 0, len(subscribers))
	for _, subscriberID := range subscribers {
		next := base
		next.RecipientID = subscriberID
		params = append(params, next)
	}

	s.notification.NotifyMany(ctx, params)
}

func knownKind(kind spec.SubscriptionKind) bool {
	return kind == spec.SubscriptionFanfic || kind == spec.SubscriptionSeries || kind == spec.SubscriptionUser
}
