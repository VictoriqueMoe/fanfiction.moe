package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	ReportRepository interface {
		dao.ReportDAO
	}

	reportRepository struct {
		dao.ReportDAO
	}
)

func NewReportRepo(d dao.ReportDAO) ReportRepository {
	return &reportRepository{ReportDAO: d}
}
