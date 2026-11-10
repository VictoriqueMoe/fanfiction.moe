package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	SuggestionRepository interface {
		dao.SuggestionDAO
	}

	suggestionRepository struct {
		dao.SuggestionDAO
	}
)

func NewSuggestionRepo(d dao.SuggestionDAO) SuggestionRepository {
	return &suggestionRepository{SuggestionDAO: d}
}
