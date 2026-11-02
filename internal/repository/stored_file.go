package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	StoredFileRepository interface {
		dao.StoredFileDAO
	}

	storedFileRepository struct {
		dao.StoredFileDAO
	}
)

func NewStoredFileRepo(d dao.StoredFileDAO) StoredFileRepository {
	return &storedFileRepository{StoredFileDAO: d}
}
