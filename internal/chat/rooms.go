package chat

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/ws"

	"github.com/google/uuid"
)

type (
	roomsService struct {
		*core
	}
)

func (r *roomsService) ListRooms(ctx context.Context, userID uuid.UUID) (*dto.ChatRoomListResponse, error) {
	rows, err := r.chatRepo.GetRoomsByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}

	rooms, err := r.roomResponses(ctx, rows, userID)
	if err != nil {
		return nil, err
	}

	return &dto.ChatRoomListResponse{Rooms: rooms}, nil
}

func (r *roomsService) GetRoom(ctx context.Context, roomID, viewerID uuid.UUID) (*dto.ChatRoomResponse, error) {
	row, err := r.chatRepo.GetRoomByID(ctx, spec.ChatRoomViewer{RoomID: roomID, ViewerID: viewerID})
	if err != nil {
		return nil, fmt.Errorf("get room: %w", err)
	}
	if row == nil || !row.IsMember {
		return nil, ErrNotMember
	}

	rooms, err := r.roomResponses(ctx, []model.ChatRoomRow{*row}, viewerID)
	if err != nil {
		return nil, err
	}

	return &rooms[0], nil
}

func (r *roomsService) DeleteChat(ctx context.Context, roomID, userID uuid.UUID) error {
	if err := r.assertRoomMember(ctx, roomID, userID); err != nil {
		return err
	}

	if err := r.chatRepo.RemoveMember(ctx, spec.ChatMemberRef{RoomID: roomID, UserID: userID}); err != nil {
		return fmt.Errorf("remove member: %w", err)
	}

	r.hub.RemoveViewer(roomID, userID)
	r.hub.SendToUser(userID, ws.Message{Type: "chat_room_deleted", Data: map[string]any{"room_id": roomID}})

	return r.deleteRoomIfDeserted(ctx, roomID)
}

func (r *roomsService) deleteRoomIfDeserted(ctx context.Context, roomID uuid.UUID) error {
	remaining, err := r.chatRepo.CountRoomMembers(ctx, roomID)
	if err != nil {
		return fmt.Errorf("count remaining members: %w", err)
	}
	if remaining > 0 {
		return nil
	}

	paths, err := r.chatRepo.DeleteRoomWithMessages(ctx, roomID)
	if err != nil {
		return err
	}

	r.uploadSvc.Delete(paths...)

	return nil
}
