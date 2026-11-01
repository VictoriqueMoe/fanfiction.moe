package repository

import (
	"fanfiction.moe/internal/dao"
)

type (
	AuditLogRepository interface {
		dao.AuditLogDAO
	}

	auditLogRepository struct {
		dao.AuditLogDAO
	}
)

func NewAuditLogRepo(d dao.AuditLogDAO) AuditLogRepository {
	return &auditLogRepository{AuditLogDAO: d}
}
