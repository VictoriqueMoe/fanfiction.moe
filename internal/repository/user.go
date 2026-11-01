package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	UserRepository interface {
		dao.UserDAO
	}

	userRepository struct {
		dao.UserDAO
	}
)

func NewUserRepo(d dao.UserDAO) UserRepository {
	return &userRepository{UserDAO: d}
}
