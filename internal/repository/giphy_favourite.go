package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	GiphyFavouriteRepository interface {
		dao.GiphyFavouriteDAO
	}

	giphyFavouriteRepository struct {
		dao.GiphyFavouriteDAO
	}
)

func NewGiphyFavouriteRepo(d dao.GiphyFavouriteDAO) GiphyFavouriteRepository {
	return &giphyFavouriteRepository{GiphyFavouriteDAO: d}
}
