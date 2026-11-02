package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	CategoryRepository interface {
		dao.CategoryDAO
	}

	categoryRepository struct {
		dao.CategoryDAO
	}
)

func NewCategoryRepo(d dao.CategoryDAO) CategoryRepository {
	return &categoryRepository{CategoryDAO: d}
}
