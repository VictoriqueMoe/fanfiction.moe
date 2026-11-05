package chat

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
)

type (
	dmService struct {
		*core
		parent *service
	}
)

func (d *dmService) ensureLockAllowsDMTo(ctx context.Context, senderID, recipientID uuid.UUID) error {
	locked, err := d.senderLocked(ctx, senderID)
	if err != nil {
		return err
	}
	if !locked {
		return nil
	}

	return d.assertAudienceHasStaff(ctx, []uuid.UUID{recipientID})
}

func (d *dmService) checkDMPreconditions(ctx context.Context, senderID, recipientID uuid.UUID) (*model.User, error) {
	if senderID == recipientID {
		return nil, ErrCannotDMSelf
	}

	recipient, err := d.userRepo.GetByID(ctx, recipientID)
	if err != nil {
		return nil, fmt.Errorf("get recipient: %w", err)
	}
	if recipient == nil {
		return nil, ErrUserNotFound
	}

	if err := d.assertPairNotBlocked(ctx, senderID, recipientID); err != nil {
		return nil, err
	}

	existingID, err := d.chatRepo.FindDMRoom(ctx, spec.ChatDMPair{UserA: senderID, UserB: recipientID})
	if err != nil {
		return nil, fmt.Errorf("find dm room: %w", err)
	}
	if existingID != uuid.Nil {
		return recipient, nil
	}

	if err := d.assertRecipientTakesMessagesFrom(ctx, recipient, senderID); err != nil {
		return nil, err
	}

	return recipient, nil
}

func (d *dmService) ResolveDMRoom(ctx context.Context, senderID, recipientID uuid.UUID) (*dto.ResolveDMResponse, error) {
	recipient, err := d.checkDMPreconditions(ctx, senderID, recipientID)
	if err != nil {
		return nil, err
	}

	resp := &dto.ResolveDMResponse{
		Recipient: *recipient.ToPublicResponse(),
	}

	existingID, err := d.chatRepo.FindDMRoom(ctx, spec.ChatDMPair{UserA: senderID, UserB: recipientID})
	if err != nil {
		return nil, fmt.Errorf("find dm room: %w", err)
	}
	if existingID == uuid.Nil {
		return resp, nil
	}

	room, err := d.parent.GetRoom(ctx, existingID, senderID)
	if err != nil {
		return nil, err
	}
	resp.Room = room

	return resp, nil
}

func (d *dmService) SendDMMessage(ctx context.Context, senderID, recipientID uuid.UUID, req dto.SendDMRequest, files []upload.FileUpload) (*dto.SendDMResponse, error) {
	if req.Body == "" && len(files) == 0 {
		return nil, ErrMissingFields
	}
	if !validClientNonce(req.ClientNonce) {
		return nil, ErrInvalidClientNonce
	}
	if req.Body != "" {
		if err := d.contentFilter.Check(ctx, req.Body); err != nil {
			return nil, err
		}
	}

	if err := d.ensureLockAllowsDMTo(ctx, senderID, recipientID); err != nil {
		return nil, err
	}
	if _, err := d.checkDMPreconditions(ctx, senderID, recipientID); err != nil {
		return nil, err
	}

	room, err := d.chatRepo.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: senderID, UserB: recipientID})
	if err != nil {
		return nil, fmt.Errorf("create dm room: %w", err)
	}

	msgResp, err := d.parent.SendMessage(ctx, senderID, room.ID, dto.SendMessageRequest{Body: req.Body, ClientNonce: req.ClientNonce}, files)
	if err != nil {
		return nil, err
	}

	roomResp, err := d.parent.GetRoom(ctx, room.ID, senderID)
	if err != nil {
		return nil, err
	}

	return &dto.SendDMResponse{
		Room:    *roomResp,
		Message: *msgResp,
	}, nil
}
