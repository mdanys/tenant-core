package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/platform/billing"
	"github.com/acme/tenantcore/internal/repository"
)

type BillingService struct {
	baseService
	subscriptions repository.SubscriptionRepository
	provider      billing.Provider
}

func NewBillingService(subscriptions repository.SubscriptionRepository, auditLogs repository.AuditLogRepository, provider billing.Provider) *BillingService {
	return &BillingService{
		baseService:   baseService{auditLogs: auditLogs},
		subscriptions: subscriptions,
		provider:      provider,
	}
}

func (s *BillingService) GetSubscription(ctx context.Context, organizationID string) (*domain.Subscription, error) {
	return s.subscriptions.GetByOrganizationID(ctx, organizationID)
}

func (s *BillingService) UpdateSubscription(ctx context.Context, actor platformauth.Actor, plan string, seats int) (*domain.Subscription, error) {
	if plan == "" || seats < 1 {
		return nil, domain.BadRequest("invalid_subscription", "plan and seat count are required", nil)
	}

	preview, err := s.provider.ApplyPlan(ctx, actor.OrganizationID, plan, seats)
	if err != nil {
		return nil, domain.Internal("billing_plan_failed", "unable to update subscription", err)
	}

	now := time.Now().UTC()
	subscription := &domain.Subscription{
		ID:             uuid.NewString(),
		OrganizationID: actor.OrganizationID,
		Plan:           preview.Plan,
		Status:         preview.Status,
		Seats:          preview.Seats,
		RenewsAt:       preview.RenewsAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if existing, err := s.subscriptions.GetByOrganizationID(ctx, actor.OrganizationID); err == nil {
		subscription.ID = existing.ID
		subscription.CreatedAt = existing.CreatedAt
	} else if !domain.HasErrorCode(err, "subscription_not_found") {
		return nil, err
	}

	if err := s.subscriptions.Upsert(ctx, subscription); err != nil {
		return nil, err
	}

	if err := s.writeAuditLog(ctx, actor, "subscription.updated", "subscription", subscription.ID, map[string]any{
		"plan":  subscription.Plan,
		"seats": subscription.Seats,
	}); err != nil {
		return nil, err
	}

	return subscription, nil
}
