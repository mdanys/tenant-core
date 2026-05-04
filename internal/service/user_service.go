package service

import (
	"context"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/repository"
)

type UserService struct {
	baseService
	users       repository.UserRepository
	memberships repository.MembershipRepository
}

func NewUserService(users repository.UserRepository, memberships repository.MembershipRepository, auditLogs repository.AuditLogRepository) *UserService {
	return &UserService{
		baseService: baseService{auditLogs: auditLogs},
		users:       users,
		memberships: memberships,
	}
}

func (s *UserService) ListByOrganization(ctx context.Context, organizationID string) ([]domain.User, error) {
	return s.users.ListByOrganization(ctx, organizationID)
}

func (s *UserService) UpdateRole(ctx context.Context, organizationID, userID string, role domain.Role) error {
	if role != domain.RoleAdmin && role != domain.RoleStaff && role != domain.RoleViewer {
		return domain.BadRequest("invalid_role", "role must be ADMIN, STAFF, or VIEWER", nil)
	}

	if err := s.memberships.UpdateRole(ctx, organizationID, userID, role); err != nil {
		return err
	}

	if actor, ok := platformauth.ActorFromContext(ctx); ok {
		return s.writeAuditLog(ctx, actor, "membership.updated", "membership", userID, map[string]any{"role": role})
	}
	return nil
}
