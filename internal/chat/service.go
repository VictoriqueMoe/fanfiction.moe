package chat

import (
	"context"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/media"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
)

type (
	Service interface {
		ResolveDMRoom(ctx context.Context, senderID, recipientID uuid.UUID) (*dto.ResolveDMResponse, error)
		SendDMMessage(ctx context.Context, senderID, recipientID uuid.UUID, req dto.SendDMRequest, files []upload.FileUpload) (*dto.SendDMResponse, error)
		ListRooms(ctx context.Context, userID uuid.UUID) (*dto.ChatRoomListResponse, error)
		GetRoom(ctx context.Context, roomID, userID uuid.UUID) (*dto.ChatRoomResponse, error)
		GetMessagesBefore(ctx context.Context, userID, roomID uuid.UUID, before string, limit int) (*dto.ChatMessageListResponse, error)
		SendMessage(ctx context.Context, senderID, roomID uuid.UUID, req dto.SendMessageRequest, files []upload.FileUpload) (*dto.ChatMessageResponse, error)
		EditMessage(ctx context.Context, messageID, actorID uuid.UUID, body string) (*dto.ChatMessageResponse, error)
		DeleteMessage(ctx context.Context, messageID, actorID uuid.UUID) error
		IsRoomMember(ctx context.Context, roomID, userID uuid.UUID) (bool, error)
		DeleteChat(ctx context.Context, roomID, userID uuid.UUID) error
		GetUnreadCount(ctx context.Context, userID uuid.UUID) (int, error)
		MarkRead(ctx context.Context, roomID, userID uuid.UUID) error
		CanSeeUpload(ctx context.Context, key string, viewerID uuid.UUID) (bool, error)
	}

	service struct {
		*core
		*dmService
		*roomsService
		*messagesService
	}
)

func NewService(
	chatRepo repository.ChatRepository,
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	subscriptionRepo repository.SubscriptionRepository,
	notifSvc notification.Service,
	blockSvc block.Service,
	uploadSvc upload.Service,
	uploader *media.Uploader,
	settingsSvc settings.Service,
	hub *ws.Hub,
	contentFilter *contentfilter.Manager,
) Service {
	c := &core{
		chatRepo:         chatRepo,
		userRepo:         userRepo,
		roleRepo:         roleRepo,
		subscriptionRepo: subscriptionRepo,
		notifSvc:         notifSvc,
		blockSvc:         blockSvc,
		uploadSvc:        uploadSvc,
		uploader:         uploader,
		settingsSvc:      settingsSvc,
		hub:              hub,
		contentFilter:    contentFilter,
	}

	svs := &service{
		core:         c,
		roomsService: &roomsService{core: c},
	}
	svs.dmService = &dmService{core: c, parent: svs}
	svs.messagesService = &messagesService{core: c, parent: svs}

	return svs
}
