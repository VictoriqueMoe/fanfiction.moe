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
		SourceID       string
		Description    string
		About          string
		ImageURL       string
		ImageCredit    string
		ImageSourceURL string
	}

	ExternalCharacterDetailsSave struct {
		CharacterID    uuid.UUID
		Description    string
		Backstory      string
		ImageURL       string
		ImageCredit    string
		ImageSourceURL string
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

	ExternalTitleStub struct {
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

	FandomSplit struct {
		SourceID  uuid.UUID
		MediaType string
		Names     []string
		Parts     []FandomPart
	}

	FandomAliasMove struct {
		SourceID uuid.UUID
		TargetID uuid.UUID
		Aliases  []string
	}

	FandomPart struct {
		Names        []string
		Aliases      []string
		MovedAliases []string
		Titles       []model.ExternalRef
	}

	ExternalLink struct {
		Chain    ExternalChain
		Complete bool
	}
)
