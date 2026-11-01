package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	InviteRepository interface {
		dao.InviteDAO
	}

	inviteRepository struct {
		dao.InviteDAO
	}
)

func NewInviteRepo(d dao.InviteDAO) InviteRepository {
	return &inviteRepository{InviteDAO: d}
}
