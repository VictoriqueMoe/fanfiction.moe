package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	KudosRepository interface {
		dao.KudosDAO
	}

	kudosRepository struct {
		dao.KudosDAO
	}
)

func NewKudosRepo(d dao.KudosDAO) KudosRepository {
	return &kudosRepository{KudosDAO: d}
}
