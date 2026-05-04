package service

import (
	"context"

	"github.com/acme/tenantcore/internal/domain"
	"github.com/acme/tenantcore/internal/repository"
)

type AuditService struct {
	auditLogs repository.AuditLogRepository
}

func NewAuditService(auditLogs repository.AuditLogRepository) *AuditService {
	return &AuditService{auditLogs: auditLogs}
}

func (s *AuditService) List(ctx context.Context, organizationID string, limit int) ([]domain.AuditLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.auditLogs.ListByOrganization(ctx, organizationID, limit)
}
