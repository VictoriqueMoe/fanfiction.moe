package spec

import (
	"bytes"

	"fanfiction.moe/internal/model"

	"github.com/google/uuid"
)

type (
	NewCharacter struct {
		CategoryID *uuid.UUID
		Name       string
		IsOriginal bool
		OwnerID    *uuid.UUID
		Status     string
		CreatedBy  uuid.UUID
	}

	CharacterMerge struct {
		SourceID uuid.UUID
		TargetID uuid.UUID
	}

	CharacterRename struct {
		ID   uuid.UUID
		Name string
	}

	CharacterMove struct {
		ID         uuid.UUID
		CategoryID uuid.UUID
	}

	CharacterNameLookup struct {
		CategoryIDs []uuid.UUID
		OwnerID     *uuid.UUID
		Name        string
	}

	CharacterProfile struct {
		ID          uuid.UUID
		Name        string
		Description string
		Backstory   string
		IsOpen      bool
	}

	CharacterImage struct {
		ID           uuid.UUID
		ImageURL     string
		ThumbnailURL string
	}

	CharacterRelationship struct {
		RelatedID uuid.UUID
		Label     string
	}

	CharacterRelationships struct {
		CharacterID   uuid.UUID
		Relationships []CharacterRelationship
	}

	CharacterPairingPage struct {
		CharacterID    uuid.UUID
		Reader         Reader
		ExcludeUserIDs []uuid.UUID
		Search         string
		Limit          int
		Offset         int
	}

	Pairing struct {
		FirstCharacterID  uuid.UUID
		SecondCharacterID uuid.UUID
		Kind              model.PairingKind
	}
)

func NewPairing(a, b uuid.UUID, kind model.PairingKind) Pairing {
	if bytes.Compare(a[:], b[:]) > 0 {
		a, b = b, a
	}

	return Pairing{FirstCharacterID: a, SecondCharacterID: b, Kind: kind}
}
