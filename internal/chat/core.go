package chat

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/media"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/role"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
)

type (
	core struct {
		chatRepo         repository.ChatRepository
		userRepo         repository.UserRepository
		roleRepo         repository.RoleRepository
		subscriptionRepo repository.SubscriptionRepository
		notifSvc         notification.Service
		blockSvc         block.Service
		uploadSvc        upload.Service
		uploader         *media.Uploader
		settingsSvc      settings.Service
		hub              *ws.Hub
		contentFilter    *contentfilter.Manager
		sideEffectsWG    sync.WaitGroup
	}
)

func formatOptionalTime(t *time.Time) string {
	if t == nil {
		return ""
	}

	return t.UTC().Format(time.RFC3339Nano)
}

func (c *core) assertRoomMember(ctx context.Context, roomID, userID uuid.UUID) error {
	isMember, err := c.chatRepo.IsMember(ctx, spec.ChatMemberRef{RoomID: roomID, UserID: userID})
	if err != nil {
		return fmt.Errorf("check membership: %w", err)
	}
	if !isMember {
		return ErrNotMember
	}

	return nil
}

func (c *core) hydrateMessageRows(ctx context.Context, rows []model.ChatMessageRow) ([]dto.ChatMessageResponse, error) {
	messageIDs := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		messageIDs[i] = row.ID
	}

	mediaBatch, err := c.chatRepo.GetMessageMediaBatch(ctx, messageIDs)
	if err != nil {
		return nil, fmt.Errorf("message media: %w", err)
	}

	messages := make([]dto.ChatMessageResponse, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, messageRowToResponse(row, model.MediaRowsToResponse(mediaBatch[row.ID])))
	}

	return messages, nil
}

func messageRowToResponse(row model.ChatMessageRow, media []dto.MediaResponse) dto.ChatMessageResponse {
	return dto.ChatMessageResponse{
		ID:     row.ID,
		RoomID: row.RoomID,
		Sender: dto.UserResponse{
			ID:          row.SenderID,
			Username:    row.SenderUsername,
			DisplayName: row.SenderDisplayName,
			AvatarURL:   row.SenderAvatarURL,
			Role:        role.Role(row.SenderRole),
		},
		Body:        row.Body,
		CreatedAt:   row.CreatedAt.UTC().Format(time.RFC3339Nano),
		Media:       media,
		ReplyTo:     replyPreviewFromRow(row),
		EditedAt:    formatOptionalTime(row.EditedAt),
		ClientNonce: row.ClientNonce,
	}
}

func replyPreviewFromRow(row model.ChatMessageRow) *dto.ChatMessageReplyPreview {
	if row.ReplyToID == nil || row.ReplyToSenderID == nil || row.ReplyToSenderName == nil || row.ReplyToBody == nil {
		return nil
	}

	return &dto.ChatMessageReplyPreview{
		ID:         *row.ReplyToID,
		SenderID:   *row.ReplyToSenderID,
		SenderName: *row.ReplyToSenderName,
		Body:       *row.ReplyToBody,
	}
}

func (c *core) roomResponses(ctx context.Context, rows []model.ChatRoomRow, viewerID uuid.UUID) ([]dto.ChatRoomResponse, error) {
	ids := []uuid.UUID{viewerID}
	for _, row := range rows {
		if row.OtherUserID != nil {
			ids = append(ids, *row.OtherUserID)
		}
	}

	users, err := c.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("room members: %w", err)
	}

	byID := make(map[uuid.UUID]dto.UserResponse, len(users))
	for _, user := range users {
		byID[user.ID] = *user.ToPublicResponse()
	}

	rooms := make([]dto.ChatRoomResponse, 0, len(rows))
	for _, row := range rows {
		members := []dto.UserResponse{byID[viewerID]}
		if row.OtherUserID != nil {
			if other, ok := byID[*row.OtherUserID]; ok {
				members = append(members, other)
			}
		}

		rooms = append(rooms, dto.ChatRoomResponse{
			ID:            row.ID,
			Members:       members,
			CreatedAt:     row.CreatedAt.UTC().Format(time.RFC3339Nano),
			LastMessageAt: formatOptionalTime(row.LastMessageAt),
			OtherReadAt:   formatOptionalTime(row.OtherLastReadAt),
			Unread:        row.Unread(),
		})
	}

	return rooms, nil
}

func (c *core) broadcastToRoomMembers(ctx context.Context, roomID uuid.UUID, msg ws.Message) error {
	members, err := c.chatRepo.GetRoomMembers(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room members: %w", err)
	}

	c.hub.SendToUsers(members, msg)

	return nil
}
