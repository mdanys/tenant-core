package service

import (
	"context"
	"strings"
	"time"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/repository"
)

type OrganizationService struct {
	baseService
	organizations repository.OrganizationRepository
}

func NewOrganizationService(organizations repository.OrganizationRepository, auditLogs repository.AuditLogRepository) *OrganizationService {
	return &OrganizationService{
		baseService:   baseService{auditLogs: auditLogs},
		organizations: organizations,
	}
}

func (s *OrganizationService) GetCurrent(ctx context.Context, organizationID string) (*domain.Organization, error) {
	return s.organizations.GetByID(ctx, organizationID)
}

func (s *OrganizationService) UpdateCurrent(ctx context.Context, organizationID, name, status string) (*domain.Organization, error) {
	organization, err := s.organizations.GetByID(ctx, organizationID)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(name) != "" {
		organization.Name = strings.TrimSpace(name)
	}
	if strings.TrimSpace(status) != "" {
		organization.Status = strings.TrimSpace(status)
	}
	organization.UpdatedAt = time.Now().UTC()

	if err := s.organizations.Update(ctx, organization); err != nil {
		return nil, err
	}

	if actor, ok := platformauth.ActorFromContext(ctx); ok {
		if err := s.writeAuditLog(ctx, actor, "organization.updated", "organization", organization.ID, map[string]any{
			"name":   organization.Name,
			"status": organization.Status,
		}); err != nil {
			return nil, err
		}
	}

	return organization, nil
}
