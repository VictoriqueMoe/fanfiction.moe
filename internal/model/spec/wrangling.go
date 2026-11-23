package spec

import (
	"github.com/google/uuid"
)

type (
	WranglingPage struct {
		Search string
		Limit  int
		Offset int
	}

	WranglingStoryQuery struct {
		CategoryID uuid.UUID
		Author     string
		Search     string
		Limit      int
		Offset     int
	}

	StorySelection struct {
		CategoryID uuid.UUID
		FanficIDs  []uuid.UUID
		Author     string
		Search     string
	}

	StoryCharacters struct {
		CategoryID uuid.UUID
		FanficIDs  []uuid.UUID
	}

	StoryRepoint struct {
		SourceID  uuid.UUID
		TargetID  uuid.UUID
		FanficIDs []uuid.UUID
	}

	LikelyMatches struct {
		CharacterIDs []uuid.UUID
		CategoryID   uuid.UUID
	}

	CharacterStories struct {
		CharacterID uuid.UUID
		ExceptIDs   []uuid.UUID
	}

	CharacterChoice struct {
		SourceID uuid.UUID
		TargetID uuid.UUID
	}

	StoryMove struct {
		ActorID    uuid.UUID
		SourceID   uuid.UUID
		TargetID   uuid.UUID
		FanficIDs  []uuid.UUID
		Characters []CharacterChoice
	}
)
