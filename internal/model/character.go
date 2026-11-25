package model

import (
	"fanfiction.moe/internal/dto"

	"github.com/google/uuid"
)

const (
	PairingRomantic PairingKind = "romantic"
	PairingPlatonic PairingKind = "platonic"
	PairingOther    PairingKind = "other"
)

type (
	PairingKind string

	CharacterSummary struct {
		ID          uuid.UUID
		CategoryID  *uuid.UUID
		Name        string
		Status      string
		MergedInto  *uuid.UUID
		IsOriginal  bool
		FanMade     bool
		IsOpen      bool
		Description string
		Owner       *UserSummary
		Image       Image
	}

	Character struct {
		CharacterSummary

		Backstory       string
		ImageCredit     string
		ImageSourceURL  string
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
		Kind        PairingKind
		StoryCount  int
		HiddenCount int
	}

	PairingMember struct {
		CharacterID uuid.UUID
		Name        string
		OwnerID     *uuid.UUID
	}

	Pairing struct {
		ID     uuid.UUID
		Kind   PairingKind
		First  PairingMember
		Second PairingMember
	}
)

func (k PairingKind) Known() bool {
	return k == PairingRomantic || k == PairingPlatonic || k == PairingOther
}

func (k PairingKind) Joiner() string {
	switch k {
	case PairingPlatonic:
		return " & "
	case PairingOther:
		return " + "
	default:
		return " × "
	}
}

func (p *Pairing) Title() string {
	return p.First.Name + p.Kind.Joiner() + p.Second.Name
}

func (c *CharacterSummary) ToResponse(aliases []string) dto.CharacterResponse {
	resp := dto.CharacterResponse{
		ID:         c.ID,
		CategoryID: c.CategoryID,
		Name:       c.Name,
		IsOriginal: c.IsOriginal,
		FanMade:    c.FanMade,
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
