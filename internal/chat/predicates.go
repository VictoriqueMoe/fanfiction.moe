package chat

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

func (c *core) assertPairNotBlocked(ctx context.Context, userID, otherID uuid.UUID) error {
	blocked, err := c.blockSvc.IsBlockedEither(ctx, userID, otherID)
	if err != nil {
		return fmt.Errorf("block check: %w", err)
	}
	if blocked {
		return ErrUserBlocked
	}

	return nil
}

func (c *core) assertBlocksAllowParticipation(ctx context.Context, userID uuid.UUID, members []uuid.UUID) error {
	for _, memberID := range members {
		if memberID == userID {
			continue
		}
		if err := c.assertPairNotBlocked(ctx, userID, memberID); err != nil {
			return err
		}
	}

	return nil
}

func (c *core) assertRecipientTakesMessagesFrom(ctx context.Context, recipient *model.User, senderID uuid.UUID) error {
	switch recipient.DMsFrom {
	case dto.DMsFromEveryone:
		return nil
	case dto.DMsFromFollowing:
		follows, err := c.subscriptionRepo.IsSubscribed(ctx, spec.SubscriptionRef{UserID: recipient.ID, TargetKind: spec.SubscriptionUser, TargetID: senderID})
		if err != nil {
			return fmt.Errorf("check recipient follows sender: %w", err)
		}
		if follows {
			return nil
		}

		return ErrDmsDisabled
	default:
		return ErrDmsDisabled
	}
}

func (c *core) senderLocked(ctx context.Context, senderID uuid.UUID) (bool, error) {
	locked, err := c.userRepo.IsLocked(ctx, senderID)
	if err != nil {
		return false, fmt.Errorf("check lock: %w", err)
	}

	return locked, nil
}

func (c *core) assertAudienceHasStaff(ctx context.Context, audience []uuid.UUID) error {
	if len(audience) == 0 {
		return ErrLockedNonStaffDM
	}

	roles, err := c.roleRepo.GetRoles(ctx, audience)
	if err != nil {
		return fmt.Errorf("get member roles: %w", err)
	}

	for _, r := range roles {
		if r.IsSiteStaff() {
			return nil
		}
	}

	return ErrLockedNonStaffDM
}

func (c *core) ensureLockAllowsRoom(ctx context.Context, senderID, roomID uuid.UUID) error {
	locked, err := c.senderLocked(ctx, senderID)
	if err != nil {
		return err
	}
	if !locked {
		return nil
	}

	members, err := c.chatRepo.GetRoomMembers(ctx, roomID)
	if err != nil {
		return fmt.Errorf("get room members: %w", err)
	}

	others := make([]uuid.UUID, 0, len(members))
	for _, memberID := range members {
		if memberID != senderID {
			others = append(others, memberID)
		}
	}

	return c.assertAudienceHasStaff(ctx, others)
}
