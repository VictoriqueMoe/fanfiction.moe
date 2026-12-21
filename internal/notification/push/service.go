package push

import (
	"context"
	"regexp"
	"slices"
	"sync/atomic"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"

	"cloud.google.com/go/auth/credentials"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"github.com/google/uuid"
	"google.golang.org/api/option"
)

const (
	messagingScope     = "https://www.googleapis.com/auth/firebase.messaging"
	maxMessagesPerCall = 500
)

type (
	Service interface {
		Register(ctx context.Context, installation spec.NewPushInstallation) error
		Send(ctx context.Context, notifications []model.Notification)
		OnSettingChanged(key config.SiteSettingKey, value string)
	}

	service struct {
		repo            repository.PushInstallationRepository
		settingsSvc     settings.Service
		credentialsFile string
		client          atomic.Pointer[messaging.Client]
	}
)

var (
	installationIDFormat = regexp.MustCompile(`^[cdef][\w-]{21}$`)
)

func NewService(repo repository.PushInstallationRepository, settingsSvc settings.Service, credentialsFile string) Service {
	s := &service{repo: repo, settingsSvc: settingsSvc, credentialsFile: credentialsFile}
	s.connect(context.Background())

	return s
}

func (s *service) OnSettingChanged(key config.SiteSettingKey, _ string) {
	if key == config.SettingPushEnabled.Key {
		s.connect(context.Background())
	}
}

func (s *service) connect(ctx context.Context) {
	s.client.Store(nil)

	if !s.settingsSvc.GetBool(ctx, config.SettingPushEnabled) {
		return
	}

	if s.credentialsFile == "" {
		logger.Ctx(ctx).Warn().Msg("push_enabled is on but FCM_CREDENTIALS_FILE is not set, phones get no push notifications")

		return
	}

	creds, err := credentials.NewCredentialsFromFile(credentials.ServiceAccount, s.credentialsFile, &credentials.DetectOptions{
		Scopes: []string{messagingScope},
	})
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("the Firebase credentials could not be read, phones get no push notifications")

		return
	}

	app, err := firebase.NewApp(ctx, nil, option.WithAuthCredentials(creds))
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("Firebase could not be set up, phones get no push notifications")

		return
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Msg("Firebase messaging could not be set up, phones get no push notifications")

		return
	}

	s.client.Store(client)
	logger.Ctx(ctx).Info().Msg("push notifications to phones are on")
}

func (s *service) Register(ctx context.Context, installation spec.NewPushInstallation) error {
	if !installationIDFormat.MatchString(installation.ID) {
		return ErrInvalidInstallation
	}

	return s.repo.Register(ctx, installation)
}

func (s *service) Send(ctx context.Context, notifications []model.Notification) {
	client := s.client.Load()
	if client == nil || len(notifications) == 0 {
		return
	}

	go s.send(context.WithoutCancel(ctx), client, notifications)
}

func (s *service) send(ctx context.Context, client *messaging.Client, notifications []model.Notification) {
	recipients := make([]uuid.UUID, 0, len(notifications))
	for _, notification := range notifications {
		recipients = append(recipients, notification.UserID)
	}

	installations, err := s.repo.ListForUsers(ctx, recipients)
	if err != nil {
		logger.Ctx(ctx).Error().Err(err).Int("recipients", len(recipients)).Msg("the phones to notify could not be loaded")

		return
	}

	for batch := range slices.Chunk(messagesFor(notifications, installations), maxMessagesPerCall) {
		result, err := client.SendEach(ctx, batch)
		if err != nil {
			logger.Ctx(ctx).Error().Err(err).Int("phones", len(batch)).Msg("push notifications not sent")

			continue
		}

		s.forgetGone(ctx, batch, result.Responses)
	}
}

func (s *service) forgetGone(ctx context.Context, batch []*messaging.Message, responses []*messaging.SendResponse) {
	gone := make([]string, 0)
	for i, response := range responses {
		if response.Success {
			continue
		}

		if messaging.IsUnregistered(response.Error) {
			gone = append(gone, batch[i].Fid)

			continue
		}

		logger.Ctx(ctx).Warn().Err(response.Error).Msg("push notification to one phone not sent")
	}

	if len(gone) == 0 {
		return
	}

	if err := s.repo.DeleteMany(ctx, gone); err != nil {
		logger.Ctx(ctx).Warn().Err(err).Int("phones", len(gone)).Msg("phones that no longer have the app could not be removed")
	}
}
