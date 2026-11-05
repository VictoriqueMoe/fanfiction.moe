package daoerr

import (
	"errors"
	"fmt"

	"fanfiction.moe/internal/model"
)

type (
	ChatMessageReplayError struct {
		Existing model.ChatMessageRow
	}
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")

	ErrInviteUnavailable = errors.New("invite code is missing or already used")

	ErrUnknownCommentKind = errors.New("unknown comment kind")
)

func (e *ChatMessageReplayError) Error() string {
	return fmt.Sprintf("message %s was already sent with this client nonce", e.Existing.ID)
}
