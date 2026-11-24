package chat

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/richtext"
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

	return recipient, nil
}

func (d *dmService) dmRoomIfAllowed(ctx context.Context, senderID uuid.UUID, recipient *model.User) (*model.ChatRoom, error) {
	room, err := d.chatRepo.GetDMRoom(ctx, spec.ChatDMPair{UserA: senderID, UserB: recipient.ID})
	if err != nil {
		return nil, fmt.Errorf("get dm room: %w", err)
	}
	if room != nil {
		return room, nil
	}

	if err := d.assertRecipientTakesMessagesFrom(ctx, recipient, senderID); err != nil {
		return nil, err
	}

	return nil, nil
}

func (d *dmService) ResolveDMRoom(ctx context.Context, senderID, recipientID uuid.UUID) (*dto.ResolveDMResponse, error) {
	recipient, err := d.checkDMPreconditions(ctx, senderID, recipientID)
	if err != nil {
		return nil, err
	}

	room, err := d.dmRoomIfAllowed(ctx, senderID, recipient)
	if err != nil {
		return nil, err
	}

	resp := &dto.ResolveDMResponse{
		Recipient: *recipient.ToPublicResponse(),
	}
	if room != nil {
		resp.Room = new(wholeRoomResponse(*room))
	}

	return resp, nil
}

func (d *dmService) SendDMMessage(ctx context.Context, senderID, recipientID uuid.UUID, req dto.SendDMRequest, files []upload.FileUpload) (*dto.SendDMResponse, error) {
	body, ok := richtext.Simple.Clean(req.Body, richtext.MaxBytes)
	if !ok {
		return nil, ErrBodyTooLong
	}
	if body == "" && len(files) == 0 {
		return nil, ErrMissingFields
	}
	if !validClientNonce(req.ClientNonce) {
		return nil, ErrInvalidClientNonce
	}
	if body != "" {
		if err := d.contentFilter.Check(ctx, body, richtext.PlainText(body)); err != nil {
			return nil, err
		}
	}

	if err := d.ensureLockAllowsDMTo(ctx, senderID, recipientID); err != nil {
		return nil, err
	}

	recipient, err := d.checkDMPreconditions(ctx, senderID, recipientID)
	if err != nil {
		return nil, err
	}

	if _, err := d.dmRoomIfAllowed(ctx, senderID, recipient); err != nil {
		return nil, err
	}

	room, err := d.chatRepo.CreateDMRoomAtomic(ctx, spec.ChatDMPair{UserA: senderID, UserB: recipientID})
	if err != nil {
		return nil, fmt.Errorf("create dm room: %w", err)
	}

	msgResp, err := d.parent.SendMessage(ctx, senderID, room.ID, dto.SendMessageRequest{Body: body, ClientNonce: req.ClientNonce}, files)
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
