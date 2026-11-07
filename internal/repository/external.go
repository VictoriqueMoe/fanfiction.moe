package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	ExternalRepository interface {
		dao.ExternalDAO
	}

	externalRepository struct {
		dao.ExternalDAO
	}
)

func NewExternalRepo(d dao.ExternalDAO) ExternalRepository {
	return &externalRepository{ExternalDAO: d}
}
