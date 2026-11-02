package notification

import (
	"context"
	"fmt"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/repository"

	"github.com/google/uuid"
)

type EditNotifyParams struct {
	AuthorID      uuid.UUID
	EditorID      uuid.UUID
	ContentType   string
	ReferenceID   uuid.UUID
	ReferenceType string
	LinkPath      string
}

func SendEditNotification(
	ctx context.Context,
	userRepo repository.UserRepository,
	notifSvc Service,
	p EditNotifyParams,
) {
	if p.AuthorID == p.EditorID {
		return
	}

	actor, err := userRepo.GetByID(ctx, p.EditorID)
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("editor_id", p.EditorID.String()).Msg("edit notice skipped, editor lookup failed")

		return
	}
	if actor == nil {
		return
	}

	message := fmt.Sprintf("your %s has been edited", p.ContentType)

	err = notifSvc.Notify(ctx, dto.NotifyParams{
		RecipientID:   p.AuthorID,
		Type:          dto.NotifContentEdited,
		ReferenceID:   p.ReferenceID,
		ReferenceType: p.ReferenceType,
		ActorID:       p.EditorID,
		Message:       message,
		EmailActor:    actor.DisplayName,
		EmailAction:   fmt.Sprintf("edited your %s", p.ContentType),
		EmailLink:     p.LinkPath,
	})
	if err != nil {
		logger.Ctx(ctx).Warn().Err(err).Str("recipient_id", p.AuthorID.String()).Msg("edit notice not sent")
	}
}
