package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/repository"
)

type FeatureFlagService struct {
	baseService
	flags repository.FeatureFlagRepository
}

func NewFeatureFlagService(flags repository.FeatureFlagRepository, auditLogs repository.AuditLogRepository) *FeatureFlagService {
	return &FeatureFlagService{
		baseService: baseService{auditLogs: auditLogs},
		flags:       flags,
	}
}

func (s *FeatureFlagService) List(ctx context.Context, organizationID string) ([]domain.FeatureFlag, error) {
	return s.flags.ListByOrganization(ctx, organizationID)
}

func (s *FeatureFlagService) Upsert(ctx context.Context, actor platformauth.Actor, key string, enabled bool) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return domain.BadRequest("feature_flag_key_required", "feature flag key is required", nil)
	}

	now := time.Now().UTC()
	if err := s.flags.Upsert(ctx, &domain.FeatureFlag{
		ID:             uuid.NewString(),
		OrganizationID: actor.OrganizationID,
		Key:            key,
		Enabled:        enabled,
		CreatedAt:      now,
		UpdatedAt:      now,
	}); err != nil {
		return err
	}

	return s.writeAuditLog(ctx, actor, "feature_flag.updated", "feature_flag", key, map[string]any{"enabled": enabled})
}
