package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	SessionRepository interface {
		dao.SessionDAO
	}

	sessionRepository struct {
		dao.SessionDAO
	}
)

func NewSessionRepo(d dao.SessionDAO) SessionRepository {
	return &sessionRepository{SessionDAO: d}
}
