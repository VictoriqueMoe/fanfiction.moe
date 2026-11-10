package model

import (
	"fmt"

	"fanfiction.moe/internal/dto"

	"github.com/google/uuid"
)

type (
	CharacterSummary struct {
		ID          uuid.UUID
		CategoryID  *uuid.UUID
		Name        string
		Status      string
		MergedInto  *uuid.UUID
		IsOriginal  bool
		IsOpen      bool
		Description string
		Owner       *UserSummary
		Image       Image
	}

	Character struct {
		CharacterSummary

		Backstory       string
		Aliases         []string
		Relationships   []CharacterRelationship
		UniverseOwnerID *uuid.UUID
	}

	CharacterRelationship struct {
		CharacterID   uuid.UUID
		RelatedID     uuid.UUID
		Label         string
		CharacterName string
		RelatedName   string
	}

	CharacterPairing struct {
		PartnerID   uuid.UUID
		PartnerName string
		StoryCount  int
	}

	PairingMember struct {
		CharacterID uuid.UUID
		Name        string
		OwnerID     *uuid.UUID
	}

	Pairing struct {
		ID     uuid.UUID
		First  PairingMember
		Second PairingMember
	}
)

func (p *Pairing) Title() string {
	return fmt.Sprintf("%s × %s", p.First.Name, p.Second.Name)
}

func (c *CharacterSummary) ToResponse(aliases []string) dto.CharacterResponse {
	resp := dto.CharacterResponse{
		ID:         c.ID,
		CategoryID: c.CategoryID,
		Name:       c.Name,
		IsOriginal: c.IsOriginal,
		Aliases:    orEmpty(aliases),
		Status:     c.Status,

		Description:       c.Description,
		ImageURL:          c.Image.URL,
		ImageThumbnailURL: c.Image.ThumbnailURL,
		IsOpen:            c.IsOpen,
	}

	if c.Owner != nil {
		resp.Owner = &dto.UserResponse{ID: c.Owner.ID, Username: c.Owner.Username}
	}

	return resp
}
