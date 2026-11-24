package chat

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/contentfilter"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/notification"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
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

func (c *core) hydrateMessageRows(ctx context.Context, rows []model.ChatMessage) ([]dto.ChatMessageResponse, error) {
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
		messages = append(messages, messageRowToResponse(row, model.MediaToResponse(mediaBatch[row.ID])))
	}

	return messages, nil
}

func messageRowToResponse(row model.ChatMessage, media []dto.MediaResponse) dto.ChatMessageResponse {
	return dto.ChatMessageResponse{
		ID:     row.ID,
		RoomID: row.RoomID,
		Sender: dto.UserResponse{
			ID:          row.Sender.ID,
			Username:    row.Sender.Username,
			DisplayName: row.Sender.DisplayName,
			AvatarURL:   row.Sender.AvatarURL,
			Role:        role.Role(row.Sender.Role),
		},
		Body:        row.Body,
		CreatedAt:   row.CreatedAt.UTC().Format(time.RFC3339Nano),
		Media:       media,
		ReplyTo:     replyPreviewFromRow(row),
		EditedAt:    formatOptionalTime(row.EditedAt),
		ClientNonce: row.ClientNonce,
	}
}

func replyPreviewFromRow(row model.ChatMessage) *dto.ChatMessageReplyPreview {
	if row.ReplyTo == nil || row.ReplyTo.SenderID == nil || row.ReplyTo.SenderName == nil || row.ReplyTo.Body == nil {
		return nil
	}

	return &dto.ChatMessageReplyPreview{
		ID:         row.ReplyTo.ID,
		SenderID:   *row.ReplyTo.SenderID,
		SenderName: *row.ReplyTo.SenderName,
		Body:       richtext.PlainText(*row.ReplyTo.Body),
	}
}

func (c *core) roomResponses(ctx context.Context, rows []model.ChatRoom, viewerID uuid.UUID) ([]dto.ChatRoomResponse, error) {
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

		rooms = append(rooms, roomToResponse(row, members))
	}

	return rooms, nil
}

func wholeRoomResponse(room model.ChatRoom) dto.ChatRoomResponse {
	members := make([]dto.UserResponse, 0, len(room.Members))
	for _, member := range room.Members {
		members = append(members, *member.ToPublicResponse())
	}

	return roomToResponse(room, members)
}

func roomToResponse(room model.ChatRoom, members []dto.UserResponse) dto.ChatRoomResponse {
	return dto.ChatRoomResponse{
		ID:            room.ID,
		Members:       members,
		CreatedAt:     room.CreatedAt.UTC().Format(time.RFC3339Nano),
		LastMessageAt: formatOptionalTime(room.LastMessageAt),
		OtherReadAt:   formatOptionalTime(room.OtherLastReadAt),
		Unread:        room.Unread(),
	}
}

func (c *core) broadcastToRoomMembers(ctx context.Context, roomID uuid.UUID, msg ws.Message) error {
	members, err := c.chatRepo.GetRoomMembers(ctx, roomID)
	if err != nil {
		return fmt.Errorf("room members: %w", err)
	}

	c.hub.SendToUsers(members, msg)

	return nil
}
