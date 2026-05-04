package billing

import (
	"context"
	"time"

	"github.com/acme/tenantcore/internal/domain"
)

type Provider interface {
	ApplyPlan(ctx context.Context, organizationID, plan string, seats int) (domain.Subscription, error)
}

type MockProvider struct{}

func (MockProvider) ApplyPlan(ctx context.Context, organizationID, plan string, seats int) (domain.Subscription, error) {
	now := time.Now().UTC()
	return domain.Subscription{
		OrganizationID: organizationID,
		Plan:           plan,
		Status:         "active",
		Seats:          seats,
		RenewsAt:       now.Add(30 * 24 * time.Hour),
	}, nil
}
