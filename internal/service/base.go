package service

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/repository"
)

type baseService struct {
	auditLogs repository.AuditLogRepository
}

func (s baseService) writeAuditLog(ctx context.Context, actor platformauth.Actor, action, entityType, entityID string, metadata map[string]any) error {
	if s.auditLogs == nil {
		return nil
	}

	payload, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	return s.auditLogs.Create(ctx, &domain.AuditLog{
		ID:             uuid.NewString(),
		OrganizationID: actor.OrganizationID,
		ActorUserID:    actor.UserID,
		Action:         action,
		EntityType:     entityType,
		EntityID:       entityID,
		Metadata:       string(payload),
		CreatedAt:      time.Now().UTC(),
	})
}

func permissionsSlice(role domain.Role) []string {
	permissions := domain.RolePermissions(role)
	values := make([]string, 0, len(permissions))
	for permission := range permissions {
		values = append(values, permission)
	}
	sort.Strings(values)
	return values
}

func normalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}
