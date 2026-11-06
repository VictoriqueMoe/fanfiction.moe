package chat

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/upload"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
)

const (
	minClientNonceLength = 16
	maxClientNonceLength = 64

	mediaSubDir = "chat"

	sideEffectTimeout = 30 * time.Second
)

type (
	messagesService struct {
		*core
		parent *service
	}
)

func splitMessageCursor(before string) (time.Time, string, error) {
	beforeTS := before
	beforeID := ""
	parts := strings.SplitN(before, "|", 2)
	if len(parts) > 0 {
		beforeTS = strings.TrimSpace(parts[0])
	}
	if len(parts) == 2 {
		candidate := strings.TrimSpace(parts[1])
		if _, err := uuid.Parse(candidate); err == nil {
			beforeID = candidate
		}
	}

	beforeTime, err := time.Parse(time.RFC3339Nano, beforeTS)
	if err != nil {
		return time.Time{}, "", ErrInvalidCursor
	}

	return beforeTime, beforeID, nil
}

func (m *messagesService) GetMessagesBefore(ctx context.Context, userID, roomID uuid.UUID, before string, limit int) (*dto.ChatMessageListResponse, error) {
	if err := m.assertRoomMember(ctx, roomID, userID); err != nil {
		return nil, err
	}

	beforeTime := time.Now().Add(time.Minute)
	beforeID := ""
	if before != "" {
		var err error
		beforeTime, beforeID, err = splitMessageCursor(before)
		if err != nil {
			return nil, err
		}
	}

	limit = bounds.NewPage(limit, 0).Limit()

	rows, err := m.chatRepo.GetMessagesBefore(ctx, spec.ChatMessageCursorPage{RoomID: roomID, ViewerID: userID, BeforeTime: beforeTime, BeforeID: beforeID, Limit: limit})
	if err != nil {
		return nil, fmt.Errorf("get messages before: %w", err)
	}

	messages, err := m.hydrateMessageRows(ctx, rows)
	if err != nil {
		return nil, err
	}

	return &dto.ChatMessageListResponse{
		Messages: messages,
		Limit:    limit,
	}, nil
}

func (m *messagesService) SendMessage(ctx context.Context, senderID, roomID uuid.UUID, req dto.SendMessageRequest, files []upload.FileUpload) (*dto.ChatMessageResponse, error) {
	if req.Body == "" && len(files) == 0 {
		return nil, ErrMissingFields
	}
	if !validClientNonce(req.ClientNonce) {
		return nil, ErrInvalidClientNonce
	}
	if req.Body != "" {
		if err := m.contentFilter.Check(ctx, req.Body); err != nil {
			return nil, err
		}
	}

	if err := m.assertRoomMember(ctx, roomID, senderID); err != nil {
		return nil, err
	}

	if err := m.ensureLockAllowsRoom(ctx, senderID, roomID); err != nil {
		return nil, err
	}

	members, err := m.chatRepo.GetRoomMembers(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("get room members: %w", err)
	}

	if err := m.assertBlocksAllowParticipation(ctx, senderID, members); err != nil {
		return nil, err
	}

	validated, err := upload.ValidateMedia(ctx, m.settingsSvc, files)
	if err != nil {
		return nil, err
	}

	var replyToID *uuid.UUID
	if req.ReplyToID != nil {
		parent, err := m.chatRepo.GetMessageByID(ctx, *req.ReplyToID)
		if err != nil {
			return nil, fmt.Errorf("get reply parent: %w", err)
		}
		if parent != nil && parent.RoomID == roomID {
			replyToID = req.ReplyToID
		}
	}

	created, err := m.chatRepo.InsertMessageAndMarkRead(ctx, spec.NewChatMessage{
		RoomID:      roomID,
		SenderID:    senderID,
		Body:        req.Body,
		ReplyToID:   replyToID,
		ClientNonce: req.ClientNonce,
	})
	if replay, ok := errors.AsType[*daoerr.ChatMessageReplayError](err); ok {
		return m.replayedMessage(ctx, roomID, replay.Existing)
	}
	if err != nil {
		return nil, err
	}

	msgID := created.ID

	mediaResponses, err := validated.Save(ctx, m.uploader, m.uploadSvc, upload.MediaTarget{
		SubDir: mediaSubDir,
		Record: func(r upload.MediaRecord) (int64, error) {
			return m.chatRepo.AddMessageMedia(ctx, r.NewMedia(msgID))
		},
		UpdateURL:   m.chatRepo.UpdateMessageMediaURL,
		UpdateThumb: m.chatRepo.UpdateMessageMediaThumbnail,
	})
	if err != nil {
		paths, delErr := m.chatRepo.DeleteMessageWithMedia(context.WithoutCancel(ctx), msgID)
		if delErr != nil {
			return nil, errors.Join(err, fmt.Errorf("roll back message %s: %w", msgID, delErr))
		}

		m.uploadSvc.Delete(paths...)

		return nil, err
	}

	resp := messageRowToResponse(*created, mediaResponses)
	if resp.Media == nil {
		resp.Media = []dto.MediaResponse{}
	}

	m.hub.SendToUsers(members, ws.Message{Type: "chat_message", Data: resp})

	recipients := make([]uuid.UUID, 0, len(members))
	for _, memberID := range members {
		if memberID != senderID {
			recipients = append(recipients, memberID)
		}
	}

	m.sideEffectsWG.Go(func() {
		m.dispatchPostSendSideEffects(roomID, senderID, msgID, recipients)
	})

	return &resp, nil
}

func (m *messagesService) replayedMessage(ctx context.Context, roomID uuid.UUID, existing model.ChatMessageRow) (*dto.ChatMessageResponse, error) {
	if existing.RoomID != roomID {
		return nil, ErrClientNonceReused
	}

	mediaBatch, err := m.chatRepo.GetMessageMediaBatch(ctx, []uuid.UUID{existing.ID})
	if err != nil {
		return nil, fmt.Errorf("reload replayed message media: %w", err)
	}

	resp := messageRowToResponse(existing, model.MediaRowsToResponse(mediaBatch[existing.ID]))

	return &resp, nil
}

func validClientNonce(nonce string) bool {
	if nonce == "" {
		return true
	}
	if len(nonce) < minClientNonceLength || len(nonce) > maxClientNonceLength {
		return false
	}

	for _, r := range nonce {
		isLetter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		isDigit := r >= '0' && r <= '9'
		if !isLetter && !isDigit && r != '-' && r != '_' {
			return false
		}
	}

	return true
}

func (m *messagesService) dispatchPostSendSideEffects(roomID, senderID, msgID uuid.UUID, recipients []uuid.UUID) {
	ctx, cancel := context.WithTimeout(context.Background(), sideEffectTimeout)
	defer cancel()

	away := make([]uuid.UUID, 0, len(recipients))
	for _, memberID := range recipients {
		if m.hub.IsUserViewing(roomID, memberID) {
			continue
		}

		away = append(away, memberID)
	}
	if len(away) == 0 {
		return
	}

	msgRef := fmt.Sprintf("chat_message:%s", msgID)
	params := make([]dto.NotifyParams, 0, len(away))
	for _, memberID := range away {
		params = append(params, dto.NotifyParams{
			RecipientID:   memberID,
			ActorID:       senderID,
			Type:          dto.NotifChatMessage,
			ReferenceID:   roomID,
			ReferenceType: msgRef,
		})
	}

	m.notifSvc.NotifyMany(ctx, params)

	for _, memberID := range away {
		total, err := m.chatRepo.CountUnreadRoomsForUser(ctx, memberID)
		if err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("user_id", memberID.String()).Msg("unread bump skipped, count failed")

			continue
		}

		m.hub.SendToUser(memberID, ws.Message{
			Type: "chat_unread_bumped",
			Data: map[string]any{
				"room_id": roomID,
				"total":   total,
			},
		})
	}
}

func (m *messagesService) GetUnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	count, err := m.chatRepo.CountUnreadRoomsForUser(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("get unread count: %w", err)
	}

	return count, nil
}

func (m *messagesService) MarkRead(ctx context.Context, roomID, userID uuid.UUID) error {
	if err := m.assertRoomMember(ctx, roomID, userID); err != nil {
		return err
	}

	if err := m.chatRepo.MarkRoomRead(ctx, spec.ChatMemberRef{RoomID: roomID, UserID: userID}); err != nil {
		return fmt.Errorf("mark room read: %w", err)
	}

	readAt := time.Now().UTC().Format(time.RFC3339Nano)

	if err := m.notifSvc.MarkChatRoomRead(ctx, userID, roomID); err != nil {
		return fmt.Errorf("mark chat room notifications read: %w", err)
	}

	total, err := m.chatRepo.CountUnreadRoomsForUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("count unread rooms: %w", err)
	}

	m.hub.SendToUser(userID, ws.Message{Type: "chat_read", Data: map[string]any{"room_id": roomID, "total": total}})

	m.fanOutReadReceipt(ctx, roomID, userID, readAt)

	return nil
}

func (m *messagesService) fanOutReadReceipt(ctx context.Context, roomID, readerID uuid.UUID, readAt string) {
	members, err := m.chatRepo.GetRoomMembers(ctx, roomID)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("room_id", roomID.String()).Msg("read receipt broadcast: member lookup failed")

		return
	}

	receipt := ws.Message{
		Type: "chat_read_receipt",
		Data: map[string]any{
			"room_id": roomID,
			"user_id": readerID,
			"read_at": readAt,
		},
	}
	for _, memberID := range members {
		if memberID == readerID {
			continue
		}

		m.hub.SendToUser(memberID, receipt)
	}
}

func (m *messagesService) IsRoomMember(ctx context.Context, roomID, userID uuid.UUID) (bool, error) {
	isMember, err := m.chatRepo.IsMember(ctx, spec.ChatMemberRef{RoomID: roomID, UserID: userID})
	if err != nil {
		return false, fmt.Errorf("check membership: %w", err)
	}

	return isMember, nil
}

func (m *messagesService) CanSeeUpload(ctx context.Context, key string, viewerID uuid.UUID) (bool, error) {
	if !strings.HasPrefix(key, mediaSubDir+"/") {
		return true, nil
	}

	if viewerID == uuid.Nil {
		return false, nil
	}

	roomID, err := m.chatRepo.GetMediaRoom(ctx, upload.URLForKey(key))
	if errors.Is(err, daoerr.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return m.chatRepo.IsMember(ctx, spec.ChatMemberRef{RoomID: roomID, UserID: viewerID})
}

func (m *messagesService) EditMessage(ctx context.Context, messageID, actorID uuid.UUID, body string) (*dto.ChatMessageResponse, error) {
	if body == "" {
		return nil, ErrMissingFields
	}
	if err := m.contentFilter.Check(ctx, body); err != nil {
		return nil, err
	}

	msg, err := m.chatRepo.GetMessageByID(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("get message: %w", err)
	}
	if msg == nil {
		return nil, ErrMessageNotFound
	}
	if msg.SenderID != actorID {
		return nil, ErrMessageEditPermission
	}

	if err := m.assertRoomMember(ctx, msg.RoomID, actorID); err != nil {
		return nil, err
	}

	if err := m.ensureLockAllowsRoom(ctx, actorID, msg.RoomID); err != nil {
		return nil, err
	}

	members, err := m.chatRepo.GetRoomMembers(ctx, msg.RoomID)
	if err != nil {
		return nil, fmt.Errorf("get room members: %w", err)
	}

	if err := m.assertBlocksAllowParticipation(ctx, actorID, members); err != nil {
		return nil, err
	}

	if err := m.chatRepo.EditMessage(ctx, spec.ChatMessageUpdate{MessageID: messageID, Body: body}); err != nil {
		return nil, fmt.Errorf("edit message: %w", err)
	}

	updated, err := m.chatRepo.GetMessageByID(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("reload message: %w", err)
	}
	if updated == nil {
		return nil, ErrMessageNotFound
	}

	mediaBatch, err := m.chatRepo.GetMessageMediaBatch(ctx, []uuid.UUID{messageID})
	if err != nil {
		return nil, fmt.Errorf("reload message media: %w", err)
	}

	resp := messageRowToResponse(*updated, model.MediaRowsToResponse(mediaBatch[messageID]))

	if err := m.broadcastToRoomMembers(ctx, msg.RoomID, ws.Message{Type: "chat_message_edited", Data: resp}); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (m *messagesService) DeleteMessage(ctx context.Context, messageID, actorID uuid.UUID) error {
	msg, err := m.chatRepo.GetMessageByID(ctx, messageID)
	if err != nil {
		return fmt.Errorf("get message: %w", err)
	}
	if msg == nil {
		return ErrMessageNotFound
	}
	if msg.SenderID != actorID {
		return ErrMessageDeletePermission
	}

	paths, err := m.chatRepo.DeleteMessageWithMedia(ctx, messageID)
	if err != nil {
		return fmt.Errorf("delete message: %w", err)
	}

	m.uploadSvc.Delete(paths...)

	return m.broadcastToRoomMembers(ctx, msg.RoomID, ws.Message{
		Type: "chat_message_deleted",
		Data: map[string]any{
			"room_id":    msg.RoomID,
			"message_id": messageID,
		},
	})
}
