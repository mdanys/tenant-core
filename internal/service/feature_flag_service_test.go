package service

import (
	"context"
	"testing"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
)

type featureFlagMockRepo struct {
	upserted *domain.FeatureFlag
}

func (m *featureFlagMockRepo) Upsert(ctx context.Context, featureFlag *domain.FeatureFlag) error {
	m.upserted = featureFlag
	return nil
}
func (m *featureFlagMockRepo) ListByOrganization(ctx context.Context, organizationID string) ([]domain.FeatureFlag, error) {
	return nil, nil
}

func TestFeatureFlagServiceUpsert(t *testing.T) {
	flagRepo := &featureFlagMockRepo{}
	auditRepo := &authMockAuditRepo{}
	svc := NewFeatureFlagService(flagRepo, auditRepo)

	actor := platformauth.Actor{
		UserID:         "user-1",
		OrganizationID: "org-1",
		Role:           domain.RoleAdmin,
		Permissions:    domain.RolePermissions(domain.RoleAdmin),
	}
	ctx := platformauth.WithActor(context.Background(), actor)

	if err := svc.Upsert(ctx, actor, "beta-dashboard", true); err != nil {
		t.Fatalf("Upsert returned error: %v", err)
	}

	if flagRepo.upserted == nil || flagRepo.upserted.Key != "beta-dashboard" || !flagRepo.upserted.Enabled {
		t.Fatalf("expected feature flag to be upserted")
	}
	if len(auditRepo.created) != 1 {
		t.Fatalf("expected audit log entry")
	}
}
