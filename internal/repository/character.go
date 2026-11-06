package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	CharacterRepository interface {
		dao.CharacterDAO
	}

	characterRepository struct {
		dao.CharacterDAO
	}
)

func NewCharacterRepo(d dao.CharacterDAO) CharacterRepository {
	return &characterRepository{CharacterDAO: d}
}
