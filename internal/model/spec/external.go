package spec

import (
	"fanfiction.moe/internal/model"

	"github.com/google/uuid"
)

type (
	ExternalListing struct {
		model.ExternalRef
		Title      string
		TitleEn    string
		TitleJa    string
		Popularity int
		StartYear  int
		Airing     bool
	}

	ExternalListings struct {
		MediaType string
		Listings  []ExternalListing
	}

	ExternalCharacter struct {
		Source   string
		SourceID string
		Name     string
		Aliases  []string
	}

	ExternalCharacterDetails struct {
		SourceID    string
		Description string
		About       string
		ImageURL    string
	}

	ExternalCharacterDetailsSave struct {
		CharacterID uuid.UUID
		Description string
		Backstory   string
		ImageURL    string
	}

	ExternalEntry struct {
		ExternalListing
		Synonyms   []string
		Parent     *ExternalListing
		Related    []ExternalListing
		Characters []ExternalCharacter
	}

	ExternalRelations struct {
		Title   model.ExternalRef
		Related []model.ExternalRef
	}

	ExternalBatch struct {
		MediaType string
		Requested []model.ExternalRef
		Entries   []ExternalEntry
	}

	ExternalSavedEntry struct {
		MediaType string
		Entry     ExternalEntry
	}

	ExternalParent struct {
		MediaType string
		Listing   ExternalListing
	}

	ExternalName struct {
		MediaType string
		Name      string
	}

	ExternalClaim struct {
		Title     model.ExternalRef
		MediaType string
		UserID    uuid.UUID
		Names     []string
	}

	ExternalWaiter struct {
		Title  model.ExternalRef
		UserID uuid.UUID
	}

	ExternalTitleCategory struct {
		Title      model.ExternalRef
		CategoryID uuid.UUID
	}

	ExternalTitleCharacters struct {
		Title      model.ExternalRef
		Characters []ExternalCharacter
	}

	ExternalFetched struct {
		Kind        model.ExternalKind
		ExternalIDs []string
	}

	ExternalChain struct {
		CategoryID uuid.UUID
		Titles     []model.ExternalRef
	}

	ExternalAliases struct {
		CategoryID uuid.UUID
		Aliases    []string
	}

	FranchiseLink struct {
		Chain     ExternalChain
		MediaType string
		MergeIDs  []uuid.UUID
		Names     []string
		Aliases   []string
		Complete  bool
	}

	ExternalLink struct {
		Chain    ExternalChain
		Complete bool
	}

	PendingCharacter struct {
		FanficID     uuid.UUID
		CategoryID   uuid.UUID
		Name         string
		PairingGroup *int
	}

	PendingCharacterKey struct {
		FanficID uuid.UUID
		Name     string
	}

	PendingCharacterOwner struct {
		FanficID uuid.UUID
		OwnerID  uuid.UUID
	}

	FanficCharacterAdd struct {
		FanficID     uuid.UUID
		CharacterID  uuid.UUID
		PairingGroup *int
	}
)
