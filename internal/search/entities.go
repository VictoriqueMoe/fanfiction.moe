package search

import (
	"fanfiction.moe/internal/model"
)

func AllEntityTypes() []model.SearchEntityType {
	return []model.SearchEntityType{
		model.SearchEntityFanfic,
		model.SearchEntityFandom,
		model.SearchEntityUniverse,
		model.SearchEntityCharacter,
		model.SearchEntityUser,
		model.SearchEntityTitle,
		model.SearchEntityAnnouncement,
	}
}
