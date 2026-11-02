package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	UploadRepository interface {
		dao.UploadDAO
	}

	uploadRepository struct {
		dao.UploadDAO
	}
)

func NewUploadRepo(d dao.UploadDAO) UploadRepository {
	return &uploadRepository{UploadDAO: d}
}
