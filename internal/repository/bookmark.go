package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	BookmarkRepository interface {
		dao.BookmarkDAO
	}

	bookmarkRepository struct {
		dao.BookmarkDAO
	}
)

func NewBookmarkRepo(d dao.BookmarkDAO) BookmarkRepository {
	return &bookmarkRepository{BookmarkDAO: d}
}
