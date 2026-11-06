package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	WranglingRepository interface {
		dao.WranglingDAO
	}

	wranglingRepository struct {
		dao.WranglingDAO
	}
)

func NewWranglingRepo(d dao.WranglingDAO) WranglingRepository {
	return &wranglingRepository{WranglingDAO: d}
}
