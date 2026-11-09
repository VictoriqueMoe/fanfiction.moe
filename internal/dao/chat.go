package dao

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	ChatDAO interface {
		FindDMRoomByPair(ctx context.Context, s spec.ChatDMPair, tx ...*sql.Tx) (*model.ChatRoom, error)
		CreateDMRoom(ctx context.Context, s spec.ChatDMPair, tx ...*sql.Tx) (*model.ChatRoom, error)
		AddDMMembers(ctx context.Context, s spec.ChatDMMembers, tx ...*sql.Tx) error
		RejoinDMMembers(ctx context.Context, s spec.ChatDMMembers, tx ...*sql.Tx) error
		GetDMRoom(ctx context.Context, s spec.ChatDMPair, tx ...*sql.Tx) (*model.ChatRoom, error)
		DeleteRoom(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) error
		GetRoomByID(ctx context.Context, s spec.ChatRoomViewer, tx ...*sql.Tx) (*model.ChatRoom, error)
		GetRoomsByUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) ([]model.ChatRoom, error)
		TouchRoomActivity(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) error
		CountUnreadRoomsForUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) (int, error)
		RemoveMember(ctx context.Context, s spec.ChatMemberRef, tx ...*sql.Tx) error
		CountRoomMembers(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) (int, error)
		IsMember(ctx context.Context, s spec.ChatMemberRef, tx ...*sql.Tx) (bool, error)
		GetRoomMembers(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error)
		MarkRoomRead(ctx context.Context, s spec.ChatMemberRef, tx ...*sql.Tx) error
		InsertMessageRow(ctx context.Context, s spec.NewChatMessage, tx ...*sql.Tx) (*model.ChatMessage, error)
		GetMessagesBefore(ctx context.Context, q spec.ChatMessageCursorPage, tx ...*sql.Tx) ([]model.ChatMessage, error)
		GetMessageByID(ctx context.Context, messageID uuid.UUID, tx ...*sql.Tx) (*model.ChatMessage, error)
		GetMediaRoom(ctx context.Context, url string, tx ...*sql.Tx) (uuid.UUID, error)
		DeleteMessages(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) error
		DeleteMessage(ctx context.Context, messageID uuid.UUID, tx ...*sql.Tx) error
		EditMessage(ctx context.Context, s spec.ChatMessageUpdate, tx ...*sql.Tx) (*model.ChatMessage, error)
		AddMessageMedia(ctx context.Context, s spec.NewMedia, tx ...*sql.Tx) (int64, error)
		GetMessageMediaBatch(ctx context.Context, messageIDs []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.Media, error)
		ListRoomMediaURLs(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) ([]string, error)
		ListMessageMediaURLs(ctx context.Context, messageID uuid.UUID, tx ...*sql.Tx) ([]string, error)
	}

	chatDAO struct {
		db *sql.DB
	}

	chatRoomBaseRow     = sqlcgen.CreateChatDMRoomRow
	chatRoomViewerRow   = sqlcgen.ListChatRoomsByUserRow
	chatRoomWholeRow    = sqlcgen.GetChatRoomByIDRow
	chatMessageJoinRow  = sqlcgen.ListChatRoomMessagesBeforeRow
	chatMessageWholeRow = sqlcgen.GetChatMessageByIDRow
)

func dmPairKey(a, b uuid.UUID) string {
	sa, sb := a.String(), b.String()
	if sa > sb {
		sa, sb = sb, sa
	}

	return sa + ":" + sb
}

func toChatRoomBase(row chatRoomBaseRow) model.ChatRoom {
	return model.ChatRoom{
		ID:            row.ID,
		CreatedBy:     row.CreatedBy,
		CreatedAt:     row.CreatedAt,
		LastMessageAt: nullableTime(row.LastMessageAt),
	}
}

func toChatRoomForViewer(row chatRoomViewerRow) model.ChatRoom {
	return model.ChatRoom{
		ID:              row.ID,
		CreatedBy:       row.CreatedBy,
		CreatedAt:       row.CreatedAt,
		LastMessageAt:   nullableTime(row.LastMessageAt),
		LastReadAt:      nullableTime(row.LastReadAt),
		IsMember:        row.IsMember,
		OtherUserID:     row.OtherUserID,
		OtherLastReadAt: nullableTime(row.OtherLastReadAt),
	}
}

func toWholeChatRoom(row chatRoomWholeRow) (*model.ChatRoom, error) {
	room := toChatRoomForViewer(chatRoomViewerRow{
		ID:              row.ID,
		CreatedBy:       row.CreatedBy,
		CreatedAt:       row.CreatedAt,
		LastMessageAt:   row.LastMessageAt,
		LastReadAt:      row.LastReadAt,
		IsMember:        row.IsMember,
		OtherUserID:     row.OtherUserID,
		OtherLastReadAt: row.OtherLastReadAt,
	})

	if err := json.Unmarshal(row.Members, &room.Members); err != nil {
		return nil, fmt.Errorf("read members of room %s: %w", row.ID, err)
	}

	return &room, nil
}

func replyToSenderName(displayName, username sql.NullString) *string {
	if displayName.Valid && displayName.String != "" {
		return new(displayName.String)
	}
	if username.Valid {
		return new(username.String)
	}

	return nil
}

func toChatReply(row chatMessageJoinRow) *model.ChatReply {
	if row.ReplyToID == nil {
		return nil
	}

	reply := &model.ChatReply{
		ID:         *row.ReplyToID,
		SenderID:   row.ReplyToSenderID,
		SenderName: replyToSenderName(row.ReplyDisplayName, row.ReplyUsername),
	}

	if row.ReplyToBody.Valid {
		reply.Body = new(row.ReplyToBody.String)
	}

	return reply
}

func toChatMessageRow(row chatMessageJoinRow) model.ChatMessage {
	msg := model.ChatMessage{
		ID:     row.ID,
		RoomID: row.RoomID,
		Sender: model.UserSummary{
			ID:          row.SenderID,
			Username:    row.Username,
			DisplayName: row.DisplayName,
			AvatarURL:   row.AvatarUrl,
			Role:        row.SenderRole,
		},
		Body:      row.Body,
		CreatedAt: row.CreatedAt,
		ReplyTo:   toChatReply(row),
		EditedAt:  nullableTime(row.EditedAt),
	}

	if row.ClientNonce.Valid {
		msg.ClientNonce = row.ClientNonce.String
	}

	return msg
}

func toWholeChatMessage(row chatMessageWholeRow) (*model.ChatMessage, error) {
	msg := toChatMessageRow(chatMessageJoinRow{
		ID:               row.ID,
		RoomID:           row.RoomID,
		SenderID:         row.SenderID,
		Username:         row.Username,
		DisplayName:      row.DisplayName,
		AvatarUrl:        row.AvatarUrl,
		SenderRole:       row.SenderRole,
		Body:             row.Body,
		CreatedAt:        row.CreatedAt,
		ReplyToID:        row.ReplyToID,
		ReplyToSenderID:  row.ReplyToSenderID,
		ReplyDisplayName: row.ReplyDisplayName,
		ReplyUsername:    row.ReplyUsername,
		ReplyToBody:      row.ReplyToBody,
		EditedAt:         row.EditedAt,
		ClientNonce:      row.ClientNonce,
	})

	if err := json.Unmarshal(row.Media, &msg.Media); err != nil {
		return nil, fmt.Errorf("read media of message %s: %w", row.ID, err)
	}

	return &msg, nil
}

func (r *chatDAO) FindDMRoomByPair(ctx context.Context, s spec.ChatDMPair, tx ...*sql.Tx) (*model.ChatRoom, error) {
	row, err := genQueries(r.db, tx).FindChatDMRoomByPair(ctx, dmPairKey(s.UserA, s.UserB))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find dm room by pair: %w", err)
	}

	return new(toChatRoomBase(chatRoomBaseRow(row))), nil
}

func (r *chatDAO) CreateDMRoom(ctx context.Context, s spec.ChatDMPair, tx ...*sql.Tx) (*model.ChatRoom, error) {
	row, err := genQueries(r.db, tx).CreateChatDMRoom(ctx, sqlcgen.CreateChatDMRoomParams{
		CreatedBy: &s.UserA,
		DmPairKey: dmPairKey(s.UserA, s.UserB),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("create dm room: %w", err)
	}

	return new(toChatRoomBase(row)), nil
}

func (r *chatDAO) AddDMMembers(ctx context.Context, s spec.ChatDMMembers, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).AddChatDMMembers(ctx, sqlcgen.AddChatDMMembersParams{RoomID: s.RoomID, UserID: s.UserA, UserID_2: s.UserB})
	if err != nil {
		return fmt.Errorf("add dm members: %w", err)
	}

	return nil
}

func (r *chatDAO) RejoinDMMembers(ctx context.Context, s spec.ChatDMMembers, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).RejoinChatDMMembers(ctx, sqlcgen.RejoinChatDMMembersParams{RoomID: s.RoomID, UserID: s.UserA, UserID_2: s.UserB})
	if err != nil {
		return fmt.Errorf("rejoin dm members: %w", err)
	}

	return nil
}

func (r *chatDAO) GetDMRoom(ctx context.Context, s spec.ChatDMPair, tx ...*sql.Tx) (*model.ChatRoom, error) {
	row, err := genQueries(r.db, tx).GetChatDMRoom(ctx, sqlcgen.GetChatDMRoomParams{
		ViewerID:  s.UserA,
		DmPairKey: dmPairKey(s.UserA, s.UserB),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get dm room: %w", err)
	}

	return toWholeChatRoom(chatRoomWholeRow(row))
}

func (r *chatDAO) DeleteRoom(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteChatRoom(ctx, roomID); err != nil {
		return fmt.Errorf("delete room: %w", err)
	}

	return nil
}

func (r *chatDAO) GetRoomByID(ctx context.Context, s spec.ChatRoomViewer, tx ...*sql.Tx) (*model.ChatRoom, error) {
	row, err := genQueries(r.db, tx).GetChatRoomByID(ctx, sqlcgen.GetChatRoomByIDParams{ViewerID: s.ViewerID, RoomID: s.RoomID})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get room: %w", err)
	}

	return toWholeChatRoom(row)
}

func (r *chatDAO) GetRoomsByUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) ([]model.ChatRoom, error) {
	rows, err := genQueries(r.db, tx).ListChatRoomsByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}

	rooms := make([]model.ChatRoom, 0, len(rows))
	for _, row := range rows {
		rooms = append(rooms, toChatRoomForViewer(row))
	}

	return rooms, nil
}

func (r *chatDAO) TouchRoomActivity(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).TouchChatRoomActivity(ctx, roomID); err != nil {
		return fmt.Errorf("touch room activity: %w", err)
	}

	return nil
}

func (r *chatDAO) CountUnreadRoomsForUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) (int, error) {
	count, err := genQueries(r.db, tx).CountUnreadChatDMRoomsForUser(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("count unread rooms: %w", err)
	}

	return int(count), nil
}

func (r *chatDAO) RemoveMember(ctx context.Context, s spec.ChatMemberRef, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).RemoveChatRoomMember(ctx, sqlcgen.RemoveChatRoomMemberParams{RoomID: s.RoomID, UserID: s.UserID})
	if err != nil {
		return fmt.Errorf("remove member: %w", err)
	}

	return nil
}

func (r *chatDAO) CountRoomMembers(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) (int, error) {
	count, err := genQueries(r.db, tx).CountChatRoomMembers(ctx, roomID)
	if err != nil {
		return 0, fmt.Errorf("count room members: %w", err)
	}

	return int(count), nil
}

func (r *chatDAO) IsMember(ctx context.Context, s spec.ChatMemberRef, tx ...*sql.Tx) (bool, error) {
	count, err := genQueries(r.db, tx).IsChatRoomMember(ctx, sqlcgen.IsChatRoomMemberParams{RoomID: s.RoomID, UserID: s.UserID})
	if err != nil {
		return false, fmt.Errorf("check membership: %w", err)
	}

	return count > 0, nil
}

func (r *chatDAO) GetRoomMembers(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).GetChatRoomMemberIDs(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("get room members: %w", err)
	}

	return ids, nil
}

func (r *chatDAO) MarkRoomRead(ctx context.Context, s spec.ChatMemberRef, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).MarkChatRoomRead(ctx, sqlcgen.MarkChatRoomReadParams{RoomID: s.RoomID, UserID: s.UserID})
	if err != nil {
		return fmt.Errorf("mark room read: %w", err)
	}

	return nil
}

func (r *chatDAO) InsertMessageRow(ctx context.Context, s spec.NewChatMessage, tx ...*sql.Tx) (*model.ChatMessage, error) {
	queries := genQueries(r.db, tx)

	clientNonce := sql.NullString{String: s.ClientNonce, Valid: s.ClientNonce != ""}

	msg, err := queries.InsertChatMessage(ctx, sqlcgen.InsertChatMessageParams{
		RoomID:      s.RoomID,
		SenderID:    s.SenderID,
		Body:        s.Body,
		ReplyToID:   s.ReplyToID,
		ClientNonce: clientNonce,
	})
	if errors.Is(err, sql.ErrNoRows) && clientNonce.Valid {
		existing, lookupErr := queries.GetChatMessageBySenderNonce(ctx, sqlcgen.GetChatMessageBySenderNonceParams{
			SenderID:    s.SenderID,
			ClientNonce: s.ClientNonce,
		})
		if lookupErr != nil {
			return nil, fmt.Errorf("load message sent with this client nonce: %w", lookupErr)
		}

		whole, err := toWholeChatMessage(chatMessageWholeRow(existing))
		if err != nil {
			return nil, err
		}

		return nil, &daoerr.ChatMessageReplayError{Existing: *whole}
	}
	if err != nil {
		return nil, fmt.Errorf("insert message: %w", err)
	}

	return new(toChatMessageRow(chatMessageJoinRow(msg))), nil
}

func (r *chatDAO) GetMessagesBefore(ctx context.Context, q spec.ChatMessageCursorPage, tx ...*sql.Tx) ([]model.ChatMessage, error) {
	rows, err := genQueries(r.db, tx).ListChatRoomMessagesBefore(ctx, sqlcgen.ListChatRoomMessagesBeforeParams{
		RoomID:     q.RoomID,
		BeforeTime: q.BeforeTime,
		BeforeID:   q.BeforeID,
		ViewerID:   q.ViewerID,
		RowLimit:   int32(q.Limit),
	})
	if err != nil {
		return nil, fmt.Errorf("get messages before: %w", err)
	}

	messages := make([]model.ChatMessage, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, toChatMessageRow(row))
	}

	return messages, nil
}

func (r *chatDAO) GetMediaRoom(ctx context.Context, url string, tx ...*sql.Tx) (uuid.UUID, error) {
	roomID, err := genQueries(r.db, tx).GetChatMediaRoom(ctx, url)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, fmt.Errorf("get media room: %w", daoerr.ErrNotFound)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("get media room: %w", err)
	}

	return roomID, nil
}

func (r *chatDAO) GetMessageByID(ctx context.Context, messageID uuid.UUID, tx ...*sql.Tx) (*model.ChatMessage, error) {
	row, err := genQueries(r.db, tx).GetChatMessageByID(ctx, messageID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get message: %w", err)
	}

	return toWholeChatMessage(row)
}

func (r *chatDAO) DeleteMessages(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteChatRoomMessages(ctx, roomID); err != nil {
		return fmt.Errorf("delete messages: %w", err)
	}

	return nil
}

func (r *chatDAO) DeleteMessage(ctx context.Context, messageID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteChatMessage(ctx, messageID); err != nil {
		return fmt.Errorf("delete message: %w", err)
	}

	return nil
}

func (r *chatDAO) EditMessage(ctx context.Context, s spec.ChatMessageUpdate, tx ...*sql.Tx) (*model.ChatMessage, error) {
	row, err := genQueries(r.db, tx).EditChatMessage(ctx, sqlcgen.EditChatMessageParams{Body: s.Body, ID: s.MessageID})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("edit message: %w", err)
	}

	return toWholeChatMessage(chatMessageWholeRow(row))
}

func (r *chatDAO) AddMessageMedia(ctx context.Context, s spec.NewMedia, tx ...*sql.Tx) (int64, error) {
	id, err := genQueries(r.db, tx).AddChatMessageMedia(ctx, sqlcgen.AddChatMessageMediaParams{
		MessageID: s.TargetID,
		MediaUrl:  s.MediaURL,
		Filename:  sql.NullString{String: s.Filename, Valid: s.Filename != ""},
		SortOrder: int32(s.SortOrder),
		IsSpoiler: s.IsSpoiler,
	})
	if err != nil {
		return 0, fmt.Errorf("add message media: %w", err)
	}

	return id, nil
}

func (r *chatDAO) GetMessageMediaBatch(ctx context.Context, messageIDs []uuid.UUID, tx ...*sql.Tx) (map[uuid.UUID][]model.Media, error) {
	if len(messageIDs) == 0 {
		return map[uuid.UUID][]model.Media{}, nil
	}

	rows, err := genQueries(r.db, tx).GetChatMessageMediaBatch(ctx, joinUUIDs(messageIDs))
	if err != nil {
		return nil, fmt.Errorf("get message media: %w", err)
	}

	media := make(map[uuid.UUID][]model.Media, len(messageIDs))
	for _, row := range rows {
		media[row.MessageID] = append(media[row.MessageID], model.Media{
			ID:        int(row.ID),
			TargetID:  row.MessageID,
			MediaURL:  row.MediaUrl,
			Filename:  row.Filename,
			SortOrder: int(row.SortOrder),
			IsSpoiler: row.IsSpoiler,
		})
	}

	return media, nil
}

func (r *chatDAO) ListRoomMediaURLs(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) ([]string, error) {
	paths, err := genQueries(r.db, tx).ListChatRoomMediaURLs(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("list room media urls: %w", err)
	}

	return paths, nil
}

func (r *chatDAO) ListMessageMediaURLs(ctx context.Context, messageID uuid.UUID, tx ...*sql.Tx) ([]string, error) {
	paths, err := genQueries(r.db, tx).ListChatMessageMediaURLs(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("list message media urls: %w", err)
	}

	return paths, nil
}
