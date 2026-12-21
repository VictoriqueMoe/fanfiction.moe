package notification

import (
	"context"
	"strings"
	"time"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/email"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification/push"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
)

const (
	notificationRetention = 90 * 24 * time.Hour
	pruneBatchSize        = 5000

	messageNotification = "notification"
	messageUnreadCount  = "unread_count"

	hiddenActorName = "Someone"
)

type (
	Service interface {
		Notify(ctx context.Context, params dto.NotifyParams) error
		NotifyMany(ctx context.Context, params []dto.NotifyParams)
		HasRecentFromActor(ctx context.Context, notifType dto.NotificationType, actorID uuid.UUID, within time.Duration) bool
		List(ctx context.Context, userID uuid.UUID, unreadOnly bool, page bounds.Page) (*dto.NotificationListResponse, error)
		Get(ctx context.Context, id int, userID uuid.UUID) (*dto.NotificationResponse, error)
		MarkRead(ctx context.Context, id int, userID uuid.UUID) error
		MarkAllRead(ctx context.Context, userID uuid.UUID) error
		MarkReadByReference(ctx context.Context, userID, referenceID uuid.UUID, types []dto.NotificationType) error
		UnreadCount(ctx context.Context, userID uuid.UUID) (int, error)
		PruneOld(ctx context.Context) (int, error)
	}

	service struct {
		repo        repository.NotificationRepository
		userRepo    repository.UserRepository
		blockRepo   repository.BlockRepository
		hub         *ws.Hub
		emailSvc    email.Service
		pushSvc     push.Service
		settingsSvc settings.Service
	}
)

func NewService(repo repository.NotificationRepository, userRepo repository.UserRepository, blockRepo repository.BlockRepository, hub *ws.Hub, emailSvc email.Service, pushSvc push.Service, settingsSvc settings.Service) Service {
	return &service{
		repo:        repo,
		userRepo:    userRepo,
		blockRepo:   blockRepo,
		hub:         hub,
		emailSvc:    emailSvc,
		pushSvc:     pushSvc,
		settingsSvc: settingsSvc,
	}
}

func survivesBlock(t dto.NotificationType) bool {
	return t == dto.NotifContentEdited || t == dto.NotifSuggestionDone
}

func (s *service) blockedBetween(ctx context.Context, params dto.NotifyParams) bool {
	if params.ActorID == uuid.Nil || survivesBlock(params.Type) {
		return false
	}

	blocked, err := s.blockRepo.IsBlockedEither(ctx, spec.BlockPairSpec{UserA: params.RecipientID, UserB: params.ActorID})
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("type", string(params.Type)).Msg("block check failed, withholding the notification")
		return true
	}

	return blocked
}

func (s *service) Notify(ctx context.Context, params dto.NotifyParams) error {
	if params.RecipientID == params.ActorID {
		return nil
	}

	if s.blockedBetween(ctx, params) {
		return nil
	}

	willConsiderEmail := params.EmailAction != ""
	var emailDupe bool
	if willConsiderEmail {
		var err error
		emailDupe, err = s.repo.HasRecentDuplicate(ctx, spec.NotificationDuplicateCheck{
			UserID:      params.RecipientID,
			Type:        params.Type,
			ReferenceID: params.ReferenceID,
			ActorID:     params.ActorID,
		})
		if err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("type", string(params.Type)).Str("recipient", params.RecipientID.String()).Msg("notification duplicate check failed, treating as not a duplicate")
		}
	}

	if params.HideActor {
		params.EmailActor = hiddenActorName
	}

	created, err := s.repo.Create(ctx, toNewNotification(params))
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("type", string(params.Type)).Str("recipient", params.RecipientID.String()).Msg("notification not saved")

		return err
	}

	s.pushNotification(ctx, created, params.RecipientID)
	s.pushSvc.Send(ctx, []model.Notification{*created})

	if willConsiderEmail && !emailDupe {
		s.sendEmail(ctx, params)
	}

	return nil
}

func (s *service) NotifyMany(ctx context.Context, params []dto.NotifyParams) {
	emailEligible := make([]dto.NotifyParams, 0)
	batchable := make([]dto.NotifyParams, 0, len(params))
	for _, p := range params {
		if p.RecipientID == p.ActorID {
			continue
		}

		if p.EmailAction != "" {
			emailEligible = append(emailEligible, p)

			continue
		}

		batchable = append(batchable, p)
	}

	s.createBatch(ctx, batchable)

	for _, p := range emailEligible {
		if err := s.Notify(ctx, p); err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("type", string(p.Type)).Str("recipient", p.RecipientID.String()).Msg("notify failed")
		}
	}
}

func (s *service) createBatch(ctx context.Context, params []dto.NotifyParams) {
	blockedByActor, unknownActors := s.blockedIDsByActor(ctx, params)

	batch := make([]spec.NewNotification, 0, len(params))
	for _, p := range params {
		if survivesBlock(p.Type) {
			batch = append(batch, toNewNotification(p))

			continue
		}

		if _, unknown := unknownActors[p.ActorID]; unknown {
			continue
		}

		if _, blocked := blockedByActor[p.ActorID][p.RecipientID]; blocked {
			continue
		}

		batch = append(batch, toNewNotification(p))
	}
	if len(batch) == 0 {
		return
	}

	created, err := s.repo.CreateMany(ctx, batch)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Int("count", len(batch)).Msg("notifications not saved")

		return
	}

	for _, row := range created {
		s.pushNotification(ctx, &row, row.UserID)
	}

	s.pushSvc.Send(ctx, created)
}

func toNewNotification(p dto.NotifyParams) spec.NewNotification {
	actorID := p.ActorID
	if p.HideActor {
		actorID = uuid.Nil
	}

	return spec.NewNotification{
		UserID:        p.RecipientID,
		Type:          p.Type,
		ReferenceID:   p.ReferenceID,
		ReferenceType: p.ReferenceType,
		ActorID:       actorID,
		Message:       p.Message,
	}
}

func (s *service) blockedIDsByActor(ctx context.Context, params []dto.NotifyParams) (map[uuid.UUID]map[uuid.UUID]struct{}, map[uuid.UUID]struct{}) {
	blockedByActor := make(map[uuid.UUID]map[uuid.UUID]struct{})
	unknown := make(map[uuid.UUID]struct{})
	looked := make(map[uuid.UUID]struct{})
	for _, p := range params {
		if p.ActorID == uuid.Nil || survivesBlock(p.Type) {
			continue
		}

		if _, done := looked[p.ActorID]; done {
			continue
		}
		looked[p.ActorID] = struct{}{}

		ids, err := s.blockRepo.GetBlockedIDs(ctx, p.ActorID)
		if err != nil {
			logger.Ctx(ctx).Error().Err(err).Str("type", string(p.Type)).Str("actor", p.ActorID.String()).Msg("block check failed, withholding the actor's notifications")
			unknown[p.ActorID] = struct{}{}

			continue
		}

		blocked := make(map[uuid.UUID]struct{}, len(ids))
		for _, id := range ids {
			blocked[id] = struct{}{}
		}
		blockedByActor[p.ActorID] = blocked
	}

	return blockedByActor, unknown
}

func (s *service) HasRecentFromActor(ctx context.Context, notifType dto.NotificationType, actorID uuid.UUID, within time.Duration) bool {
	recent, err := s.repo.HasRecentFromActor(ctx, spec.NotificationActorRecency{Type: notifType, ActorID: actorID, Within: within})
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("type", string(notifType)).Str("actor", actorID.String()).Msg("recent notification lookup failed")
		return false
	}

	return recent
}

func (s *service) sendEmail(ctx context.Context, params dto.NotifyParams) {
	recipient, err := s.userRepo.GetByID(ctx, params.RecipientID)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("type", string(params.Type)).Str("recipient_id", params.RecipientID.String()).Msg("notification email skipped, recipient lookup failed")

		return
	}
	if recipient == nil || recipient.Email == "" || !recipient.EmailNotifications {
		return
	}

	subject, body, err := email.NotificationEmail(email.NotificationEmailData{
		ActorName: params.EmailActor,
		Action:    params.EmailAction,
		Title:     params.EmailTitle,
		Quote:     params.EmailQuote,
		LinkURL:   s.absoluteLink(ctx, params.EmailLink),
		SiteName:  s.settingsSvc.Get(ctx, config.SettingSiteName),
	})
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("recipient_id", params.RecipientID.String()).Msg("notification email not rendered")

		return
	}

	if err := s.emailSvc.Send(ctx, recipient.Email, subject, body); err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("recipient_id", params.RecipientID.String()).Msg("failed to send notification email")
	}
}

func (s *service) absoluteLink(ctx context.Context, link string) string {
	if link == "" {
		return ""
	}

	if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
		return link
	}

	return s.settingsSvc.Get(ctx, config.SettingBaseURL) + link
}

func (s *service) pushNotification(ctx context.Context, row *model.Notification, recipientID uuid.UUID) {
	s.hub.SendToUser(recipientID, ws.Message{
		Type: messageNotification,
		Data: row.ToResponse(),
	})

	s.pushUnreadCount(ctx, recipientID)
}

func (s *service) pushUnreadCount(ctx context.Context, userID uuid.UUID) {
	count, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("user_id", userID.String()).Msg("unread count not pushed")

		return
	}

	s.hub.SendToUser(userID, ws.Message{
		Type: messageUnreadCount,
		Data: dto.UnreadCountResponse{Count: count},
	})
}

func (s *service) List(ctx context.Context, userID uuid.UUID, unreadOnly bool, page bounds.Page) (*dto.NotificationListResponse, error) {
	rows, total, err := s.repo.ListByUser(ctx, spec.NotificationListing{UserID: userID, UnreadOnly: unreadOnly, Limit: page.Limit(), Offset: page.Offset()})
	if err != nil {
		return nil, err
	}

	notifications := make([]dto.NotificationResponse, len(rows))
	for i, row := range rows {
		notifications[i] = row.ToResponse()
	}

	return &dto.NotificationListResponse{
		Notifications: notifications,
		Total:         total,
		Limit:         page.Limit(),
		Offset:        page.Offset(),
	}, nil
}

func (s *service) Get(ctx context.Context, id int, userID uuid.UUID) (*dto.NotificationResponse, error) {
	row, err := s.repo.GetByID(ctx, spec.NotificationLookup{ID: id, UserID: userID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrNotFound
	}

	return new(row.ToResponse()), nil
}

func (s *service) MarkRead(ctx context.Context, id int, userID uuid.UUID) error {
	if err := s.repo.MarkRead(ctx, spec.NotificationLookup{ID: id, UserID: userID}); err != nil {
		return err
	}

	s.pushUnreadCount(ctx, userID)

	return nil
}

func (s *service) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.MarkAllRead(ctx, userID); err != nil {
		return err
	}

	s.pushUnreadCount(ctx, userID)

	return nil
}

func (s *service) MarkReadByReference(ctx context.Context, userID, referenceID uuid.UUID, types []dto.NotificationType) error {
	err := s.repo.MarkReadByReference(ctx, spec.NotificationReferenceRead{UserID: userID, ReferenceID: referenceID, Types: types})
	if err != nil {
		return err
	}

	s.pushUnreadCount(ctx, userID)

	return nil
}

func (s *service) UnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	return s.repo.UnreadCount(ctx, userID)
}

func (s *service) PruneOld(ctx context.Context) (int, error) {
	cutoff := time.Now().Add(-notificationRetention)

	total := 0
	for {
		deleted, err := s.repo.DeleteOlderThanBatch(ctx, spec.NotificationPruneBatch{Cutoff: cutoff, Limit: pruneBatchSize})
		if err != nil {
			return total, err
		}

		total += int(deleted)
		if deleted < int64(pruneBatchSize) {
			break
		}
	}

	return total, nil
}
