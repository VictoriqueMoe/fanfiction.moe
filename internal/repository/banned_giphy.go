package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	BannedGiphyRepository interface {
		dao.BannedGiphyDAO
	}

	bannedGiphyRepository struct {
		dao.BannedGiphyDAO
	}
)

func NewBannedGiphyRepo(d dao.BannedGiphyDAO) BannedGiphyRepository {
	return &bannedGiphyRepository{BannedGiphyDAO: d}
}
