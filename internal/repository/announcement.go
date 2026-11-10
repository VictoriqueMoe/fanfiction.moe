package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	AnnouncementRepository interface {
		dao.AnnouncementDAO
	}

	announcementRepository struct {
		dao.AnnouncementDAO
	}
)

func NewAnnouncementRepo(d dao.AnnouncementDAO) AnnouncementRepository {
	return &announcementRepository{AnnouncementDAO: d}
}
